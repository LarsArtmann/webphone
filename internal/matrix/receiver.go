package matrix

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/larsartmann/webphone/internal/chatloop"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/store"
)

// peerRooms returns the current room→peer view of the DM map (the
// inverse of m.direct): the receiver resolves which conversation a
// timeline event belongs to through it.
func (c *Client) peerRooms() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	inverse := make(map[string]string, len(c.dmRooms))
	for peer, room := range c.dmRooms {
		if _, taken := inverse[room]; !taken {
			inverse[room] = peer
		}
	}
	return inverse
}

// applyDirect folds one m.direct account-data event into the DM map.
func (c *Client) applyDirect(ev accountDataEvent) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for peer, rooms := range ev.Content {
		list, ok := rooms.([]any)
		if !ok || len(list) == 0 {
			continue
		}
		if room, ok := list[0].(string); ok && room != "" {
			c.dmRooms[peer] = room
		}
	}
}

// Cursor persists the sync resume point across restarts. The
// composition root backs it with the app_flags table (one home).
type Cursor interface {
	Load(ctx context.Context) (string, error)
	Save(ctx context.Context, token string) error
}

// Receiver is the matrix inbound lane: a sync loop that turns DM
// timeline events into inbound messages. Encrypted rooms and non-DM
// rooms are skipped LOUDLY (WARN) — a skipped message is a documented
// limit, never a silent lie. One limit, documented here instead of a
// comment at every skip: a per-event store failure logs ERROR and the
// loop advances (a poison message must not wedge the receiver forever;
// the homeserver keeps the history as the recovery source).
type Receiver struct {
	client *Client
	owner  domain.Extension
	sink   chatloop.Sink
	cursor Cursor
	log    *slog.Logger
}

// NewReceiver builds the receiver; all dependencies are injected, so
// tests drive it with a fake cursor and an in-memory sink.
func NewReceiver(client *Client, owner domain.Extension, sink chatloop.Sink, cursor Cursor, log *slog.Logger) *Receiver {
	return &Receiver{client: client, owner: owner, sink: sink, cursor: cursor, log: chatloop.Default(log)}
}

// Run blocks on the sync loop until ctx is done. Errors back off on
// the shared jittered ladder (Rejections stop the loop loudly — see
// chatloop.Backoff); every successful round persists the cursor
// BEFORE the next long-poll, so a crash loses at most the live batch.
func (r *Receiver) Run(ctx context.Context) error {
	attempt := 1
	for {
		if err := ctx.Err(); err != nil {
			return nil
		}
		since, err := r.cursor.Load(ctx)
		if err != nil {
			r.log.Error("matrix: load sync cursor", "error", err)
			var stop error
			attempt, stop = chatloop.Backoff(ctx, r.log, "matrix: retrying cursor load", err, attempt, 30*time.Second)
			if stop != nil {
				return stop
			}
			continue
		}
		timeout := 30 * time.Second
		if since == "" {
			timeout = 0 // initial snapshot returns immediately
		}
		resp, err := r.client.Sync(ctx, since, timeout)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			// Self-heal arms (both self-limiting: they only fire on a
			// RESUMED sync — since != "" — so a poisoned cursor can force
			// at most one reset, and a fresh sync that still fails falls
			// through to the ordinary ladder):
			//   poisoned cursor: the homeserver refused the saved token
			//     (400 Rejection) — the resume point is corrupt, so drop
			//     it and take the next sync fresh (an auth failure is
			//     NOT this: resetting cannot fix a bad token, so the
			//     ordinary ladder still stops loudly on it);
			//   oversized answer: the backlog this cursor resumes blew
			//     the read cap — the same resume point reproduces the
			//     same overflow forever, so drop it and re-sync fresh.
			//     The reset rides the backoff ladder (a Transient) so a
			//     pathological every-window-oversized homeserver cannot
			//     hot-spin the loop.
			if since != "" && poisonedCursor(err) {
				r.resetCursor(ctx, "matrix: the homeserver refused the saved sync cursor — resuming from a fresh sync", err)
				attempt = 1
				continue
			}
			if since != "" && isTooLarge(err) {
				r.resetCursor(ctx, "matrix: the sync answer exceeded the read cap — resetting to a fresh sync", err)
				var stop error
				attempt, stop = chatloop.Backoff(ctx, r.log, "matrix: re-syncing fresh", err, attempt, 30*time.Second)
				if stop != nil {
					return stop
				}
				continue
			}
			var stop error
			attempt, stop = chatloop.Backoff(ctx, r.log, "matrix: sync", err, attempt, 30*time.Second)
			if stop != nil {
				return stop
			}
			continue
		}
		attempt = 1
		r.ingest(ctx, resp)
		if err := r.cursor.Save(ctx, resp.NextBatch); err != nil {
			r.log.Error("matrix: save sync cursor", "error", err)
		}
	}
}

// poisonedCursor reports a sync Rejection that names the CURSOR as the
// problem: the homeserver refused a resumed sync with M_UNKNOWN over a
// 400 (an unknown since-token). An auth failure (401 M_UNKNOWN_TOKEN)
// is NOT a poisoned cursor — resetting cannot fix a bad token, and the
// ordinary ladder must stop loudly on it.
func poisonedCursor(err error) bool {
	hs, ok := errors.AsType[*homeserverError](err)
	return ok && hs.Status == http.StatusBadRequest && hs.ErrCode == "M_UNKNOWN"
}

// isTooLarge reports the oversized-answer verdict (matrix.too_large,
// Transient): the resumed backlog is beyond the read cap and will
// reproduce the overflow on every retry until the cursor resets.
func isTooLarge(err error) bool {
	_, ok := errors.AsType[oversizedError](err)
	return ok
}

// resetCursor is the self-heal arms' ONE home: drop the poisoned
// resume point so the next sync starts fresh (the Warn names why).
func (r *Receiver) resetCursor(ctx context.Context, reason string, cause error) {
	r.log.Warn(reason, "error", cause)
	if err := r.cursor.Save(ctx, ""); err != nil {
		r.log.Error("matrix: save empty cursor", "error", err)
	}
}

// ingest turns one sync response into inbound messages.
func (r *Receiver) ingest(ctx context.Context, resp syncResponse) {
	for _, ev := range resp.AccountData.Events {
		if ev.Type == "m.direct" {
			r.client.applyDirect(ev)
		}
	}
	roomPeer := r.client.peerRooms()
	for room, joined := range resp.Rooms.Join {
		peer, isDM := roomPeer[room]
		for _, ev := range joined.Timeline.Events {
			if ev.Sender == r.client.userID {
				continue // our own sends echo back; the outbound row is the truth
			}
			if !isDM {
				r.log.Warn("matrix: skipped event in a non-DM room (v1: DMs only)", "room", room, "event", ev.EventID)
				continue
			}
			r.ingestEvent(ctx, peer, ev)
		}
		if isDM {
			r.ingestReceipts(ctx, joined.Ephemeral.Events)
		}
	}
}

// ingestReceipts turns m.receipt ephemera into outbound delivery
// advances: a peer's m.read on an event id names OUR message in that
// room (the sender records the homeserver event id as provider_ref),
// so the receipt is a Delivered verdict through the same machine a
// provider webhook rides. Receipts for events webphone never
// correlated (inbound messages, other clients' history) answer
// store.ErrNotFound and are benign by construction.
func (r *Receiver) ingestReceipts(ctx context.Context, events []ephemeralEvent) {
	for _, ev := range events {
		if ev.Type != "m.receipt" {
			continue
		}
		var content receiptContent
		if err := json.Unmarshal(ev.Content, &content); err != nil {
			r.log.Warn("matrix: unreadable m.receipt content", "error", err)
			continue
		}
		for eventID, byType := range content {
			for reader := range byType["m.read"] {
				if reader == r.client.userID {
					continue // our own read echo is not a delivery fact
				}
				if err := r.sink.RemoteRead(ctx, eventID); err != nil {
					if errors.Is(err, store.ErrNotFound) {
						continue
					}
					r.log.Warn("matrix: apply read receipt", "event", eventID, "error", err)
				}
			}
		}
	}
}

// ingestEvent maps one timeline event onto the inbound pipeline.
func (r *Receiver) ingestEvent(ctx context.Context, peer string, ev roomEvent) {
	switch ev.Type {
	case "m.room.encrypted":
		r.log.Warn("matrix: skipped an encrypted event (v1: plaintext rooms only)", "peer", peer, "event", ev.EventID)
	case "m.room.message":
		switch ev.Content.MsgType {
		case "m.text":
			from, err := domain.ParseAddress(domain.NetworkMatrix, peer)
			if err != nil {
				r.log.Error("matrix: peer address", "peer", peer, "error", err)
				return
			}
			inbound := domain.InboundMessage{
				Owner:      r.owner,
				From:       from,
				Body:       ev.Content.Body,
				ReceivedAt: time.UnixMilli(ev.OriginServerTS),
			}
			r.deliver(ctx, inbound)
		case "m.image", "m.file":
			r.ingestMedia(ctx, peer, ev)
		default:
			// notices, emotes, locations...: not conversation text
			r.log.Debug("matrix: skipped non-text message", "peer", peer, "msgtype", ev.Content.MsgType)
		}
	}
}

// ingestMedia downloads one media event's content and delivers it as
// an attachment-bearing inbound message.
func (r *Receiver) ingestMedia(ctx context.Context, peer string, ev roomEvent) {
	from, err := domain.ParseAddress(domain.NetworkMatrix, peer)
	if err != nil {
		r.log.Error("matrix: peer address", "peer", peer, "error", err)
		return
	}
	data, mimeType, err := r.client.Download(ctx, ev.Content.URL)
	if err != nil {
		r.log.Error("matrix: download media", "peer", peer, "event", ev.EventID, "error", err)
		return
	}
	if mimeType == "" {
		mimeType = ev.Content.Info.MimeType
	}
	name := ev.Content.Body
	if name == "" {
		name = "matrix-attachment"
	}
	inbound := domain.InboundMessage{
		Owner:      r.owner,
		From:       from,
		Body:       "",
		ReceivedAt: time.UnixMilli(ev.OriginServerTS),
		Attachments: []domain.AttachmentContent{{
			Name:     name,
			MimeType: mimeType,
			Bytes:    data,
		}},
	}
	r.deliver(ctx, inbound)
}

func (r *Receiver) deliver(ctx context.Context, inbound domain.InboundMessage) {
	if _, err := r.sink.Receive(ctx, inbound); err != nil {
		r.log.Error("matrix: ingest inbound message", "peer", inbound.From.String(), "error", err)
	}
}
