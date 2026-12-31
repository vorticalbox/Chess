package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/vorticalbox/chess/internal/engine/uci"
)

const (
	// engineKillTimeout is how long a wedged Stockfish child may ignore
	// stop/quit before the wrapper kills it.
	engineKillTimeout = 500 * time.Millisecond

	// defaultEngineCallTimeout is applied when a caller context has no
	// deadline, so a hung engine cannot block forever.
	defaultEngineCallTimeout = 30 * time.Second
)

// errEngineHang is returned when the child fails to answer stop/isready
// within the kill timeout.
var errEngineHang = errors.New("engine hang")

// recoverHook runs after every successful handshake, including respawn.
// Opponent engines re-apply the last OpponentConfig here. cfg is the last
// config stored on the process, or nil when none has been recorded.
type recoverHook func(ctx context.Context, client *uci.Client, cfg *OpponentConfig) error

// engineProcess owns one Stockfish UCI subprocess: start, quit/kill,
// per-call deadlines, single crash/hang retry, and Close semantics.
// Analysis and opponent wrappers share this lifecycle.
type engineProcess struct {
	mu sync.Mutex

	path           string
	role           string
	client         *uci.Client
	adapter        uci.Adapter
	closed         bool
	starts         int
	defaultTimeout time.Duration
	killTimeout    time.Duration
	startFn        func(ctx context.Context, path string) (*uci.Client, uci.Adapter, error)
	hook           recoverHook
	lastOpponent   *OpponentConfig
}

func newEngineProcess(path, role string) *engineProcess {
	return &engineProcess{
		path:           path,
		role:           role,
		defaultTimeout: defaultEngineCallTimeout,
		killTimeout:    engineKillTimeout,
		startFn:        startUCIEngine,
	}
}

func startUCIEngine(ctx context.Context, path string) (*uci.Client, uci.Adapter, error) {
	adapter, err := uci.NewExecAdapter(path)
	if err != nil {
		return nil, nil, err
	}
	client := uci.NewClient(adapter)
	if err := client.Handshake(ctx); err != nil {
		_ = adapter.Close()
		_ = client.Close()
		return nil, nil, err
	}
	return client, adapter, nil
}

// setRecoverHook installs the callback invoked after handshake on start
// and after every respawn. Opponent recovery re-applies OpponentConfig here.
func (p *engineProcess) setRecoverHook(hook recoverHook) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hook = hook
}

// setLastOpponentConfig records the config recovery must re-apply.
func (p *engineProcess) setLastOpponentConfig(cfg OpponentConfig) {
	p.mu.Lock()
	defer p.mu.Unlock()
	copied := cfg
	p.lastOpponent = &copied
}

// lastOpponentConfig returns a copy of the last stored opponent config.
func (p *engineProcess) lastOpponentConfig() (OpponentConfig, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.lastOpponent == nil {
		return OpponentConfig{}, false
	}
	return *p.lastOpponent, true
}

// Start launches the child, runs the UCI handshake, and applies the recover hook.
func (p *engineProcess) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrEngineClosed
	}
	if p.client != nil {
		return nil
	}
	return p.startLocked(ctx)
}

// Close sends quit, waits up to the kill timeout, then kills if needed.
// Repeated calls are safe no-ops. After Close, recovery must not respawn.
func (p *engineProcess) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	return p.shutdownLocked()
}

// Do runs fn against the live UCI client. When ctx has no deadline, a
// default per-call timeout is applied. EOF, broken pipe, and hang trigger
// one kill+respawn+retry. After Close, Do returns ErrEngineClosed.
func (p *engineProcess) Do(ctx context.Context, fn func(context.Context, *uci.Client) error) error {
	if fn == nil {
		return errors.New("nil engine call")
	}
	if ctx == nil {
		return errors.New("nil context")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return ErrEngineClosed
	}
	if p.client == nil {
		if err := p.startLocked(ctx); err != nil {
			return err
		}
	}

	err := p.invokeLocked(ctx, fn)
	if err == nil {
		return nil
	}
	if p.closed {
		return ErrEngineClosed
	}
	if !p.recoverable(err) {
		return err
	}

	slog.Warn("engine subprocess recovery",
		"role", p.role,
		"error", err,
		"class", recoveryClass(err),
	)

	if recErr := p.respawnLocked(ctx); recErr != nil {
		if p.closed {
			return ErrEngineClosed
		}
		return recErr
	}
	if p.closed {
		return ErrEngineClosed
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return p.invokeLocked(ctx, fn)
}

func (p *engineProcess) startLocked(ctx context.Context) error {
	if p.closed {
		return ErrEngineClosed
	}
	callCtx, cancel := p.withDeadline(ctx)
	defer cancel()

	client, adapter, err := p.startFn(callCtx, p.path)
	if err != nil {
		return err
	}
	p.starts++
	if p.hook != nil {
		if hookErr := p.hook(callCtx, client, p.lastOpponent); hookErr != nil {
			p.client = client
			p.adapter = adapter
			p.killLocked()
			return hookErr
		}
	}
	p.client = client
	p.adapter = adapter
	return nil
}

func (p *engineProcess) invokeLocked(ctx context.Context, fn func(context.Context, *uci.Client) error) error {
	if p.closed {
		return ErrEngineClosed
	}
	if p.client == nil {
		return errors.New("engine process not started")
	}

	callCtx, cancel := p.withDeadline(ctx)
	defer cancel()

	client := p.client
	errCh := make(chan error, 1)
	go func() {
		errCh <- fn(callCtx, client)
	}()

	select {
	case err := <-errCh:
		return err
	case <-callCtx.Done():
		timer := time.NewTimer(p.killTimeout)
		defer timer.Stop()
		select {
		case err := <-errCh:
			if err == nil {
				return nil
			}
			if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("%w: %v", errEngineHang, err)
			}
			return err
		case <-timer.C:
			// Unblock the in-flight UCI call first. Client.Close needs the
			// client mutex that Go still holds until Recv returns.
			if p.adapter != nil {
				_ = p.adapter.Close()
			}
			<-errCh
			p.killLocked()
			if ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
				return fmt.Errorf("%w: %v", errEngineHang, ctx.Err())
			}
			return errEngineHang
		}
	}
}

func (p *engineProcess) respawnLocked(ctx context.Context) error {
	if p.closed {
		return ErrEngineClosed
	}
	p.killLocked()
	if p.closed {
		return ErrEngineClosed
	}
	return p.startLocked(ctx)
}

func (p *engineProcess) shutdownLocked() error {
	client := p.client
	adapter := p.adapter
	p.client = nil
	p.adapter = nil
	if client == nil {
		return nil
	}

	quitDone := make(chan struct{})
	go func() {
		defer close(quitDone)
		_ = client.Quit()
	}()

	timer := time.NewTimer(p.killTimeout)
	defer timer.Stop()
	select {
	case <-quitDone:
	case <-timer.C:
		if adapter != nil {
			_ = adapter.Close()
		}
		<-quitDone
	}
	if adapter != nil {
		_ = adapter.Close()
	}
	return client.Close()
}

func (p *engineProcess) killLocked() {
	client := p.client
	adapter := p.adapter
	p.client = nil
	p.adapter = nil
	if adapter != nil {
		_ = adapter.Close()
	}
	if client != nil {
		_ = client.Close()
	}
}

func (p *engineProcess) withDeadline(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	timeout := p.defaultTimeout
	if timeout <= 0 {
		timeout = defaultEngineCallTimeout
	}
	return context.WithTimeout(ctx, timeout)
}

func (p *engineProcess) recoverable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrEngineClosed) {
		return false
	}
	if errors.Is(err, errEngineHang) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) || errors.Is(err, syscall.EPIPE) {
		return true
	}
	if errors.Is(err, uci.ErrClosed) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "eof") ||
		strings.Contains(msg, "engine closed stdout") ||
		strings.Contains(msg, "adapter closed")
}

func recoveryClass(err error) string {
	switch {
	case errors.Is(err, errEngineHang) || errors.Is(err, context.DeadlineExceeded):
		return "hang"
	case errors.Is(err, syscall.EPIPE) || strings.Contains(strings.ToLower(err.Error()), "broken pipe"):
		return "broken_pipe"
	default:
		return "eof"
	}
}
