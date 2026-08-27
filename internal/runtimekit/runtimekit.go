// Package runtimekit provides lifecycle-aware primitives used by API pipelines.
package runtimekit

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// PollClient models a downstream poller that must stop with its request.
type PollClient struct {
	calls atomic.Int64
	stop  chan struct{}
	once  sync.Once
}

func NewPollClient() *PollClient { return &PollClient{stop: make(chan struct{})} }

func (c *PollClient) Poll(ctx context.Context) error {
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stop:
			return nil
		case <-ticker.C:
			c.calls.Add(1)
		}
	}
}

func (c *PollClient) Calls() int64 { return c.calls.Load() }
func (c *PollClient) Stop()        { c.once.Do(func() { close(c.stop) }) }

type DownstreamError struct {
	Code      string
	Retryable bool
}

func (e *DownstreamError) Error() string { return "downstream rejected request: " + e.Code }

func NormalizeDownstream(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("adapter response: %w", err)
}

func IsRetryable(err error) bool {
	var target *DownstreamError
	return errors.As(err, &target) && target.Retryable
}

// SnapshotCache owns every byte slice stored in or returned from the cache.
type SnapshotCache struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func NewSnapshotCache() *SnapshotCache { return &SnapshotCache{data: make(map[string][]byte)} }

func (c *SnapshotCache) Put(key string, payload []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = append([]byte(nil), payload...)
}

func (c *SnapshotCache) Get(key string) []byte {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]byte(nil), c.data[key]...)
}

type Checker interface{ Check(string) error }

type PrefixChecker struct{ Prefix string }

func (c *PrefixChecker) Check(value string) error {
	if c == nil {
		return errors.New("checker is not configured")
	}
	if len(value) < len(c.Prefix) || value[:len(c.Prefix)] != c.Prefix {
		return errors.New("endpoint prefix rejected")
	}
	return nil
}

func BuildChecker(enabled bool, prefix string) Checker {
	if !enabled {
		return nil
	}
	return &PrefixChecker{Prefix: prefix}
}

// Produce owns closing out, including validation failures. Closing out on
// every return path guarantees that any values already sent can still be
// drained by the receiver and that a range loop terminates even when an
// empty endpoint aborts the run early.
func Produce(values []string, out chan<- string) error {
	defer close(out)
	for _, value := range values {
		if value == "" {
			return errors.New("empty endpoint")
		}
		out <- value
	}
	return nil
}

type BuiltRoute struct {
	Name    string
	Targets []string
}

type RouteBuilder struct {
	mu      sync.Mutex
	current *BuiltRoute
}

func (b *RouteBuilder) Build(name string, targets []string) (route *BuiltRoute, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			route = nil
			err = fmt.Errorf("route build failed: %v", recovered)
		}
	}()
	candidate := &BuiltRoute{Name: name, Targets: append([]string(nil), targets...)}
	if len(targets) == 0 {
		panic("route has no targets")
	}
	b.mu.Lock()
	b.current = candidate
	b.mu.Unlock()
	return candidate, nil
}

type PermitPool struct {
	permits chan struct{}
	inUse   atomic.Int64
}

func NewPermitPool(limit int) *PermitPool { return &PermitPool{permits: make(chan struct{}, limit)} }

type Permit struct {
	pool *PermitPool
	once sync.Once
}

func (p *PermitPool) Acquire() (*Permit, error) {
	select {
	case p.permits <- struct{}{}:
		p.inUse.Add(1)
		return &Permit{pool: p}, nil
	default:
		return nil, errors.New("downstream permit exhausted")
	}
}

func (p *Permit) Close() {
	p.once.Do(func() {
		<-p.pool.permits
		p.pool.inUse.Add(-1)
	})
}

func (p *PermitPool) InUse() int64 { return p.inUse.Load() }

type VersionedState struct {
	Version int
	Status  string
}

type VersionStore struct {
	mu    sync.Mutex
	state VersionedState
}

func (s *VersionStore) Update(next VersionedState) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if next.Version <= s.state.Version {
		return false
	}
	s.state = next
	return true
}

func (s *VersionStore) Get() VersionedState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

type RequestState struct {
	Identity string
	Tags     []string
}

type RequestPool struct{ pool sync.Pool }

func NewRequestPool() *RequestPool {
	p := &RequestPool{}
	p.pool.New = func() any { return &RequestState{} }
	return p
}

func resetRequestState(state *RequestState) {
	state.Identity = ""
	state.Tags = state.Tags[:0]
}

func (p *RequestPool) Get() *RequestState {
	state := p.pool.Get().(*RequestState)
	resetRequestState(state)
	return state
}

func (p *RequestPool) Put(state *RequestState) {
	resetRequestState(state)
	p.pool.Put(state)
}

type TxStore struct {
	mu        sync.Mutex
	writes    int
	committed bool
}

type Tx struct {
	store   *TxStore
	written bool
}

func (s *TxStore) Begin() *Tx { return &Tx{store: s} }
func (tx *Tx) Write()         { tx.written = true }
func (tx *Tx) Commit() error {
	if !tx.written {
		return errors.New("nothing written")
	}
	tx.store.mu.Lock()
	defer tx.store.mu.Unlock()
	tx.store.writes++
	tx.store.committed = true
	return nil
}
func (tx *Tx) Rollback() error {
	tx.written = false
	return nil
}
func (s *TxStore) Writes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writes
}

type Publisher struct {
	mu       sync.Mutex
	attempts int
	events   int
}

func (p *Publisher) Publish() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.attempts++
	if p.attempts == 1 {
		return errors.New("publisher temporarily unavailable")
	}
	p.events++
	return nil
}

func (p *Publisher) Counts() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.attempts, p.events
}
