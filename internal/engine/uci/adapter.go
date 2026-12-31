package uci

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

const maxUCILine = 1024 * 1024

// Adapter is the injectable UCI transport. Send writes one command line
// (without requiring the caller to add a newline). Recv returns the next
// engine output line. Close releases the transport.
type Adapter interface {
	Send(cmd string) error
	Recv() (string, error)
	Close() error
}

// ExecAdapter talks to a UCI engine subprocess over stdin/stdout pipes.
type ExecAdapter struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	scanner *bufio.Scanner
	mu      sync.Mutex
	closed  bool
}

// NewExecAdapter starts the engine at path and returns an adapter wired to
// its stdin and stdout. Stderr is discarded.
func NewExecAdapter(path string) (*ExecAdapter, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("uci: empty engine path")
	}
	cmd := exec.Command(path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("uci: stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("uci: stdout pipe: %w", err)
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, fmt.Errorf("uci: start %s: %w", path, err)
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), maxUCILine)
	return &ExecAdapter{cmd: cmd, stdin: stdin, scanner: scanner}, nil
}

// Send writes cmd plus a newline to the engine stdin.
func (a *ExecAdapter) Send(cmd string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("uci: adapter closed")
	}
	if _, err := io.WriteString(a.stdin, cmd+"\n"); err != nil {
		return err
	}
	return nil
}

// Recv reads the next stdout line from the engine.
func (a *ExecAdapter) Recv() (string, error) {
	if a.scanner.Scan() {
		return strings.TrimRight(a.scanner.Text(), "\r"), nil
	}
	if err := a.scanner.Err(); err != nil {
		return "", err
	}
	return "", io.EOF
}

// Close closes stdin, kills the child if it is still running, and waits.
func (a *ExecAdapter) Close() error {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return nil
	}
	a.closed = true
	stdin := a.stdin
	cmd := a.cmd
	a.mu.Unlock()

	var errs []error
	if stdin != nil {
		errs = append(errs, stdin.Close())
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		// A killed child reports a non-zero wait status; that is expected
		// during teardown and is not a Close failure.
		_ = cmd.Wait()
	}
	return errors.Join(errs...)
}

// FakeAdapter is an in-memory Adapter for tests. Commands are recorded;
// Recv returns lines queued by Push or by an optional Send handler.
type FakeAdapter struct {
	mu      sync.Mutex
	sent    []string
	lines   chan string
	closed  chan struct{}
	once    sync.Once
	handler func(cmd string)
}

// NewFakeAdapter returns an empty fake transport.
func NewFakeAdapter() *FakeAdapter {
	return &FakeAdapter{
		lines:  make(chan string, 256),
		closed: make(chan struct{}),
	}
}

// SetHandler installs a callback invoked after each Send. The handler may
// Push response lines. A nil handler disables automatic replies.
func (f *FakeAdapter) SetHandler(handler func(cmd string)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handler = handler
}

// Push queues engine output lines for Recv.
func (f *FakeAdapter) Push(lines ...string) {
	for _, line := range lines {
		select {
		case <-f.closed:
			return
		case f.lines <- line:
		}
	}
}

// Commands returns a copy of commands received via Send.
func (f *FakeAdapter) Commands() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.sent))
	copy(out, f.sent)
	return out
}

// Send records cmd and invokes the handler, if any.
func (f *FakeAdapter) Send(cmd string) error {
	f.mu.Lock()
	select {
	case <-f.closed:
		f.mu.Unlock()
		return errors.New("uci: adapter closed")
	default:
	}
	f.sent = append(f.sent, cmd)
	handler := f.handler
	f.mu.Unlock()
	if handler != nil {
		handler(cmd)
	}
	return nil
}

// Recv returns the next queued line, or io.EOF after Close.
func (f *FakeAdapter) Recv() (string, error) {
	select {
	case line := <-f.lines:
		return line, nil
	case <-f.closed:
		select {
		case line := <-f.lines:
			return line, nil
		default:
			return "", io.EOF
		}
	}
}

// Close unblocks Recv with io.EOF. It is safe to call more than once.
func (f *FakeAdapter) Close() error {
	f.once.Do(func() {
		close(f.closed)
	})
	return nil
}
