package uci

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrClosed is returned by Client methods after Close.
var ErrClosed = errors.New("uci: client closed")

// GoParams selects the UCI "go" limits. Positive Nodes, Depth, and
// MoveTime values are emitted; SearchMoves restricts the root move list.
type GoParams struct {
	Nodes       int
	Depth       int
	MoveTime    time.Duration
	SearchMoves []string
}

// SearchResult is the outcome of one Go search. Lines holds the latest
// scored MultiPV info for each multipv index, ordered by MultiPV.
type SearchResult struct {
	BestMove BestMove
	Lines    []Info
}

// HandshakeInfo is captured from the uci/isready exchange.
type HandshakeInfo struct {
	Name   string
	EloMin int
	EloMax int
	HasElo bool
}

// Client is a lightweight UCI session over an Adapter. Commands are
// serialized. A background reader lets Go honor ctx.Done by sending stop.
type Client struct {
	adapter Adapter

	mu     sync.Mutex
	closed bool
	hs     HandshakeInfo

	lines   chan string
	readErr chan error
	done    chan struct{}
	once    sync.Once
}

// NewClient starts a Client on adapter. The caller owns Handshake and Close.
func NewClient(adapter Adapter) *Client {
	c := &Client{
		adapter: adapter,
		lines:   make(chan string, 32),
		readErr: make(chan error, 1),
		done:    make(chan struct{}),
	}
	go c.readLoop()
	return c
}

// Open starts the engine at path, wraps it in a Client, and runs Handshake.
func Open(ctx context.Context, path string) (*Client, error) {
	adapter, err := NewExecAdapter(path)
	if err != nil {
		return nil, err
	}
	c := NewClient(adapter)
	if err := c.Handshake(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) readLoop() {
	for {
		line, err := c.adapter.Recv()
		if err != nil {
			select {
			case c.readErr <- err:
			case <-c.done:
			}
			return
		}
		select {
		case c.lines <- line:
		case <-c.done:
			return
		}
	}
}

// Handshake sends uci, waits for uciok (capturing id name and UCI_Elo
// min/max), then sends isready and waits for readyok.
func (c *Client) Handshake(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return err
	}
	if err := c.send("uci"); err != nil {
		return err
	}
	var hs HandshakeInfo
	if err := c.readUntil(ctx, func(line string) (bool, error) {
		if name, ok := ParseIDName(line); ok {
			hs.Name = name
		}
		if min, max, ok := ParseUCIElo(line); ok {
			hs.EloMin, hs.EloMax, hs.HasElo = min, max, true
		}
		return strings.TrimSpace(line) == "uciok", nil
	}); err != nil {
		return err
	}
	if err := c.send("isready"); err != nil {
		return err
	}
	if err := c.readUntil(ctx, func(line string) (bool, error) {
		return strings.TrimSpace(line) == "readyok", nil
	}); err != nil {
		return err
	}
	c.hs = hs
	return nil
}

// HandshakeInfo returns the identity and UCI_Elo range from Handshake.
func (c *Client) HandshakeInfo() HandshakeInfo {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hs
}

// UCIEloRange returns the handshake UCI_Elo min/max when the engine
// advertised that option.
func (c *Client) UCIEloRange() (min, max int, ok bool) {
	hs := c.HandshakeInfo()
	return hs.EloMin, hs.EloMax, hs.HasElo
}

// IsReady sends isready and waits for readyok.
func (c *Client) IsReady(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return err
	}
	if err := c.send("isready"); err != nil {
		return err
	}
	return c.readUntil(ctx, func(line string) (bool, error) {
		return strings.TrimSpace(line) == "readyok", nil
	})
}

// SetOption sends "setoption name <name> value <value>".
func (c *Client) SetOption(name, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return err
	}
	return c.send(fmt.Sprintf("setoption name %s value %s", name, value))
}

// PositionFEN sends "position fen <fen>".
func (c *Client) PositionFEN(fen string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return err
	}
	return c.send("position fen " + fen)
}

// Go sends a go command and collects MultiPV info until bestmove.
// If ctx is cancelled after the search starts, Go sends stop and keeps
// reading until bestmove so the protocol stays in sync.
func (c *Client) Go(ctx context.Context, params GoParams) (SearchResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return SearchResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return SearchResult{}, err
	}
	if err := c.send(formatGo(params)); err != nil {
		return SearchResult{}, err
	}

	byPV := map[int]Info{}
	stopped := false
	for {
		line, err := c.waitSearchLine(ctx, &stopped)
		if err != nil {
			return SearchResult{}, err
		}
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "bestmove") {
			bm, err := ParseBestMove(trim)
			if err != nil {
				return SearchResult{}, err
			}
			return SearchResult{BestMove: bm, Lines: sortedLines(byPV)}, nil
		}
		if !strings.HasPrefix(trim, "info") {
			continue
		}
		info, err := ParseInfo(trim)
		if err != nil {
			continue
		}
		if info.ScoreCP == nil && info.ScoreMate == nil && len(info.PV) == 0 {
			continue
		}
		idx := info.MultiPV
		if idx <= 0 {
			idx = 1
		}
		byPV[idx] = info
	}
}

func (c *Client) waitSearchLine(ctx context.Context, stopped *bool) (string, error) {
	for {
		if !*stopped {
			select {
			case <-ctx.Done():
				if err := c.send("stop"); err != nil {
					return "", err
				}
				*stopped = true
				continue
			case err := <-c.readErr:
				return "", wrapReadErr(err)
			case line := <-c.lines:
				return line, nil
			case <-c.done:
				return "", ErrClosed
			}
		}
		select {
		case err := <-c.readErr:
			return "", wrapReadErr(err)
		case line := <-c.lines:
			return line, nil
		case <-c.done:
			return "", ErrClosed
		}
	}
}

// Stop sends the UCI stop command.
func (c *Client) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return err
	}
	return c.send("stop")
}

// Quit sends the UCI quit command.
func (c *Client) Quit() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.guard(); err != nil {
		return err
	}
	return c.send("quit")
}

// Close sends quit when possible, then closes the adapter. It is idempotent.
func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	_ = c.send("quit")
	c.mu.Unlock()

	c.once.Do(func() { close(c.done) })
	if c.adapter != nil {
		return c.adapter.Close()
	}
	return nil
}

func (c *Client) readUntil(ctx context.Context, done func(string) (bool, error)) error {
	for {
		line, err := c.waitLine(ctx)
		if err != nil {
			return err
		}
		ok, err := done(line)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
}

func (c *Client) waitLine(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case err := <-c.readErr:
		return "", wrapReadErr(err)
	case line := <-c.lines:
		return line, nil
	case <-c.done:
		return "", ErrClosed
	}
}

func (c *Client) send(cmd string) error {
	if c.adapter == nil {
		return errors.New("uci: nil adapter")
	}
	return c.adapter.Send(cmd)
}

func (c *Client) guard() error {
	if c.closed {
		return ErrClosed
	}
	return nil
}

func formatGo(p GoParams) string {
	parts := []string{"go"}
	if p.Depth > 0 {
		parts = append(parts, "depth", fmt.Sprintf("%d", p.Depth))
	}
	if p.Nodes > 0 {
		parts = append(parts, "nodes", fmt.Sprintf("%d", p.Nodes))
	}
	if p.MoveTime > 0 {
		ms := p.MoveTime / time.Millisecond
		if ms <= 0 {
			ms = 1
		}
		parts = append(parts, "movetime", fmt.Sprintf("%d", ms))
	}
	if len(p.SearchMoves) > 0 {
		parts = append(parts, "searchmoves")
		parts = append(parts, p.SearchMoves...)
	}
	return strings.Join(parts, " ")
}

func sortedLines(byPV map[int]Info) []Info {
	if len(byPV) == 0 {
		return nil
	}
	keys := make([]int, 0, len(byPV))
	for k := range byPV {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	out := make([]Info, 0, len(keys))
	for _, k := range keys {
		out = append(out, byPV[k])
	}
	return out
}

func wrapReadErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, io.EOF) {
		return fmt.Errorf("uci: engine closed stdout: %w", err)
	}
	return err
}
