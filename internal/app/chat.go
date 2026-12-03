package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/larsartmann/go-error-family"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/matrix"
	"github.com/larsartmann/webphone/internal/messaging"
	"github.com/larsartmann/webphone/internal/signal"
	"github.com/larsartmann/webphone/internal/store"
	"github.com/samber/do/v2"
)

// chatBootTimeout bounds the boot-time reachability checks below; it
// is deliberately short — a slow homeserver must not stall boot, the
// receiver retries in the background anyway.
const chatBootTimeout = 10 * time.Second

// wireChatNetworks builds the optional chat-network lanes: senders
// register behind their config gate, receivers come back as loops the
// caller starts with the app context. Config-absent → nothing
// registers, nothing runs: the product stays byte-identical.
//
// Boot doctrine (mirrors SSO's lazy discovery): a WRONG configuration
// (bad token, refused identity) fails the boot — the lane must never
// half-exist; an UNREACHABLE peer (homeserver down, daemon not yet
// started) only WARNs — the phone keeps working and the receiver
// retries with backoff.
func wireChatNetworks(
	cfg config.Config, injector *do.RootScope, db *sql.DB, log *slog.Logger,
) ([]chatLane, error) {
	var loops []chatLane
	//nolint:branching-flow // MustInvoke in the composition root is doctrine (DO-1 fail-fast miswires); arch-test pins it to internal/app
	messagingSvc := do.MustInvoke[*messaging.Service](injector)

	if cfg.Matrix.Enabled() {
		client := matrix.New(matrix.ClientConfig{Homeserver: cfg.Matrix.Homeserver, UserID: cfg.Matrix.UserID, Token: cfg.Matrix.AccessToken})
		bootCtx, cancel := context.WithTimeout(context.Background(), chatBootTimeout)
		if err := client.Whoami(bootCtx); err != nil {
			cancel()
			if errorfamily.Classify(err) == errorfamily.Rejection {
				return nil, wrapf("matrix: %w", err)
			}
			log.Warn("matrix: homeserver unreachable at boot; the receiver retries in the background", "error", err)
		} else {
			cancel()
		}
		owner := cfg.Matrix.Owner
		if err := messagingSvc.RegisterSender(domain.NetworkMatrix, client); err != nil {
			return nil, wrapf("matrix: %w", err)
		}
		receiver := matrix.NewReceiver(client, owner, messagingSvc, appFlagCursor{db: db, key: "matrix.sync_cursor"}, log)
		loops = append(loops, chatLane{name: "matrix", run: receiver.Run})
		log.Info("matrix lane wired", "homeserver", cfg.Matrix.Homeserver, "user", cfg.Matrix.UserID, "owner", cfg.Matrix.Owner.String())
	}

	if cfg.Signal.Enabled() {
		client := signal.New(cfg.Signal.SocketPath, cfg.Signal.Account, log)
		owner := cfg.Signal.Owner
		if err := messagingSvc.RegisterSender(domain.NetworkSignal, client); err != nil {
			return nil, wrapf("signal: %w", err)
		}
		// The socket may legitimately not exist yet at boot (service
		// ordering); the receiver's ping loop reconnects with backoff,
		// so the boot check would only duplicate it. Wiring is enough.
		receiver := signal.NewReceiver(client, owner, messagingSvc, messagingSvc, cfg.Signal.AttachmentsDir, log)
		loops = append(loops, chatLane{name: "signal", run: receiver.Run})
		log.Info("signal lane wired", "socket", cfg.Signal.SocketPath, "account", cfg.Signal.Account, "owner", cfg.Signal.Owner.String(), "attachments_dir", cfg.Signal.AttachmentsDir)
	}

	return loops, nil
}

// appFlagCursor adapts the app_flags table onto the matrix sync
// cursor: one home (store.FlagValue/SetFlag), one key per lane.
type appFlagCursor struct {
	db  *sql.DB
	key string
}

func (c appFlagCursor) Load(ctx context.Context) (string, error) {
	value, _, err := store.FlagValue(ctx, c.db, c.key)
	return value, err
}

func (c appFlagCursor) Save(ctx context.Context, token string) error {
	return store.SetFlag(ctx, c.db, c.key, token)
}

// chatLane is one started receiver: the name rides the supervisor's
// exit line and its health leg, so the operator reads WHICH intake died.
type chatLane struct {
	name string
	run  func(context.Context) error
}

// chatLoopDrain bounds how long a Shutdown waits for the receiver loops
// to observe their cancellation; the loops are ctx-bound and poll with
// chatloop.Sleep, so they return well inside this on a healthy exit.
const chatLoopDrain = 5 * time.Second

// chatLoops supervises the chat-network receiver loops: ONE Shutdowner
// the container's cascade waits on (the loops used to be bare
// goroutines ctx-bound only), and ONE health leg — a receiver that
// EXITS while the app lives is a dead intake lane, so the leg fails
// readiness until restart instead of living on as one Error line.
type chatLoops struct {
	log *slog.Logger

	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	exited []string
}

func newChatLoops(log *slog.Logger) *chatLoops {
	return &chatLoops{log: log}
}

// Arm binds the loops' lifetime to the app context (called by
// App.Start); a loop started before Arm runs under a canceled context
// and exits at once — Start cannot be reached without it.
func (l *chatLoops) Arm(ctx context.Context) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ctx, l.cancel = context.WithCancel(ctx)
}

// Go runs one receiver loop under the supervisor.
func (l *chatLoops) Go(name string, run func(context.Context) error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx == nil {
		return
	}
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		err := run(l.ctx)
		if err == nil || l.ctx.Err() != nil {
			return
		}
		l.log.Error("chat receiver loop exited", "lane", name, "error", err)
		l.mu.Lock()
		l.exited = append(l.exited, name)
		l.mu.Unlock()
	}()
}

// HealthCheck fails while any lane has died; the name rides the error
// because the probe reports one service ("chat-loops"), not per lane.
func (l *chatLoops) HealthCheck(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.exited) == 0 {
		return nil
	}
	return fmt.Errorf("chat receiver loop exited: %s", strings.Join(l.exited, ", "))
}

// Shutdown cancels the loops and waits for them, bounded.
func (l *chatLoops) Shutdown() error {
	l.mu.Lock()
	cancel := l.cancel
	l.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	done := make(chan struct{})
	go func() {
		l.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-time.After(chatLoopDrain):
		return errors.New("chat receiver loops did not stop within " + chatLoopDrain.String())
	}
}
