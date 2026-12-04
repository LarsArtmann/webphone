package chatloop

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// TestNextDelayJittersWithinTheLadder pins the go-retry contract the
// receivers inherit: attempt n waits the exponential base (1s·2^(n−1),
// capped) plus up to 50% additive jitter — never below the base, never
// above min(1.5·base, max). Attempt 6's base exceeds the 30s cap, so
// the whole window collapses onto the cap exactly.
func TestNextDelayJittersWithinTheLadder(t *testing.T) {
	cases := []struct {
		attempt int
		max     time.Duration
		lo, hi  time.Duration
	}{
		{1, 30 * time.Second, time.Second, 1500 * time.Millisecond},
		{2, 30 * time.Second, 2 * time.Second, 3 * time.Second},
		{3, 30 * time.Second, 4 * time.Second, 6 * time.Second},
		{5, 30 * time.Second, 16 * time.Second, 24 * time.Second},
		{6, 30 * time.Second, 30 * time.Second, 30 * time.Second},
	}
	for _, tc := range cases {
		for range 50 {
			got := nextDelay(tc.attempt, tc.max)
			if got < tc.lo || got > tc.hi {
				t.Fatalf("nextDelay(%d) = %s, want within [%s, %s]", tc.attempt, got, tc.lo, tc.hi)
			}
		}
	}
}

// TestBackoffStopsOnRejection pins the loud stop: a Rejection-classified
// failure ends the loop immediately (the cause is the returned error,
// no attempt consumed, no sleep) with an Error line naming the
// permanence — the Supervisor reads that error to fail its health leg.
func TestBackoffStopsOnRejection(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	err := errorfamily.NewRejection("matrix.token", "matrix: token revoked")

	ladder := NewLadder(30 * time.Second)

	stop := ladder.Backoff(t.Context(), log, "matrix: sync", err)

	if !errors.Is(stop, err) {
		t.Fatalf("a Rejection must come back as the loop's error, got %v", stop)
	}
	if ladder.attempt != 1 {
		t.Fatalf("attempt = %d, want 1 (a permanent failure consumes nothing)", ladder.attempt)
	}
	for _, want := range []string{"ERROR", "matrix: sync", "permanent"} {
		if !bytes.Contains(buf.Bytes(), []byte(want)) {
			t.Errorf("log missing %q: %s", want, buf.String())
		}
	}
}

// TestBackoffArmsNextAttemptOnTransient pins the retry path: a
// Transient-classified failure warns, waits the attempt's jittered
// delay (shrunk here), and arms the next attempt with no error; a
// canceled context during that wait ends the loop with the context's
// error; Reset returns the ladder to its first rung.
func TestBackoffArmsNextAttemptOnTransient(t *testing.T) {
	oldWait := firstWait
	firstWait = time.Millisecond
	t.Cleanup(func() { firstWait = oldWait })

	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	err := errorfamily.WrapTransient(context.Canceled, "signal.connect", "signal: dial")

	ladder := NewLadder(30 * time.Second)
	stop := ladder.Backoff(t.Context(), log, "signal: daemon unreachable", err)
	if stop != nil || ladder.attempt != 2 {
		t.Fatalf("stop=%v attempt=%d, want nil/2 after a transient failure", stop, ladder.attempt)
	}
	if !bytes.Contains(buf.Bytes(), []byte("WARN")) {
		t.Errorf("a retryable failure must warn: %s", buf.String())
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	stop = ladder.Backoff(ctx, log, "signal: daemon unreachable", err)
	if !errors.Is(stop, context.Canceled) {
		t.Fatalf("a canceled context must end the loop with its error, got %v", stop)
	}
	if ladder.attempt != 2 {
		t.Fatalf("attempt = %d, want 2 (a canceled wait consumes nothing)", ladder.attempt)
	}
	ladder.Reset()
	if ladder.attempt != 1 {
		t.Fatalf("attempt = %d after Reset, want 1", ladder.attempt)
	}
}

func TestSleepEndsOnContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if Sleep(ctx, time.Minute) {
		t.Fatal("a canceled context must end the sleep immediately")
	}
	if !Sleep(t.Context(), time.Millisecond) {
		t.Fatal("a live context must let the nap finish")
	}
}

func TestDefaultResolvesNil(t *testing.T) {
	if Default(nil) == nil {
		t.Fatal("nil must resolve to the slog default")
	}
	log := Default(nil)
	if Default(log) != log {
		t.Fatal("a set logger must pass through unchanged")
	}
}
