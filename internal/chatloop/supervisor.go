package chatloop

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// LoopDrain bounds how long a Shutdown waits for the receiver loops
// to observe their cancellation; the loops are ctx-bound and poll with
// chatloop.Sleep, so they return well inside this on a healthy exit.
const LoopDrain = 5 * time.Second

// Lane is one started receiver: the name rides the supervisor's exit
// line and its health leg, so the operator reads WHICH intake died.
type Lane struct {
	Name string
	Run  func(context.Context) error
}

// Supervisor runs the chat-network receiver loops for the composition
// root: ONE Shutdowner the container's cascade waits on (the loops
// used to be bare goroutines ctx-bound only), and ONE health leg — a
// receiver that EXITS while the app lives is a dead intake lane, so
// the leg fails until restart instead of living on as one Error line.
type Supervisor struct {
	log *slog.Logger

	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	exited []string
}

func NewSupervisor(log *slog.Logger) *Supervisor {
	return &Supervisor{log: log}
}

// Arm binds the loops' lifetime to the app context (called by
// App.Start); a loop started before Arm runs under a canceled context
// and exits at once — Start cannot be reached without it.
func (s *Supervisor) Arm(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ctx, s.cancel = context.WithCancel(ctx)
}

// Go runs one receiver loop under the supervisor.
func (s *Supervisor) Go(name string, run func(context.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		err := run(s.ctx)
		if err == nil || s.ctx.Err() != nil {
			return
		}
		s.log.Error("chat receiver loop exited", "lane", name, "error", err)
		s.mu.Lock()
		s.exited = append(s.exited, name)
		s.mu.Unlock()
	}()
}

// HealthCheck fails while any lane has died; the name rides the error
// because the probe reports one service ("chat-loops"), not per lane.
func (s *Supervisor) HealthCheck(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.exited) == 0 {
		return nil
	}
	return deadLanesError{lanes: append([]string(nil), s.exited...)}
}

// deadLanesError names every receiver lane that exited while the app
// lived; the probe reports one service ("chat-loops"), not per lane.
type deadLanesError struct {
	lanes []string
}

func (e deadLanesError) Error() string {
	return "chat receiver loop exited: " + strings.Join(e.lanes, ", ")
}

// drainTimeoutError answers a Shutdown whose loops outlived LoopDrain.
type drainTimeoutError struct{}

func (drainTimeoutError) Error() string {
	return "chat receiver loops did not stop within " + LoopDrain.String()
}

// Shutdown cancels the loops and waits for them, bounded.
func (s *Supervisor) Shutdown() error {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	// The waiter answers on a buffered channel, so a Shutdown that gave
	// up first never blocks the goroutine it leaves behind.
	stopped := make(chan error, 1)
	go func() {
		s.wg.Wait()
		stopped <- nil
	}()
	timer := time.NewTimer(LoopDrain)
	defer timer.Stop()
	for {
		select {
		case err := <-stopped:
			return err
		case <-timer.C:
			return drainTimeoutError{}
		}
	}
}
