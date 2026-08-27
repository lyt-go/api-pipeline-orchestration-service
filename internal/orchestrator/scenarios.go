// Package orchestrator coordinates request and state lifecycles across pipeline components.
package orchestrator

import (
	"context"
	"errors"
	"reflect"
	"sync"

	"apiorchestration/internal/runtimekit"
)

func RunRequest(ctx context.Context, client *runtimekit.PollClient) error {
	return client.Poll(ctx)
}

func InvokeWithRetry(call func() error, attempts int) (int, error) {
	var err error
	for n := 1; n <= attempts; n++ {
		err = runtimekit.NormalizeDownstream(call())
		if err == nil || !runtimekit.IsRetryable(err) {
			return n, err
		}
	}
	return attempts, err
}

type BatchCollector struct {
	cache *runtimekit.SnapshotCache
	gate  <-chan struct{}
}

func NewBatchCollector(cache *runtimekit.SnapshotCache, gate <-chan struct{}) *BatchCollector {
	return &BatchCollector{cache: cache, gate: gate}
}

func (c *BatchCollector) Submit(key string, payload []byte) <-chan []byte {
	owned := append([]byte(nil), payload...)
	result := make(chan []byte, 1)
	go func() {
		<-c.gate
		c.cache.Put(key, owned)
		result <- append([]byte(nil), owned...)
	}()
	return result
}

func ValidateEndpoint(checker runtimekit.Checker, endpoint string) error {
	if checker == nil {
		return nil
	}
	value := reflect.ValueOf(checker)
	if value.Kind() == reflect.Pointer && value.IsNil() {
		return nil
	}
	return checker.Check(endpoint)
}

func CollectEndpoints(values []string) ([]string, error) {
	out := make(chan string)
	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		errCh <- runtimekit.Produce(values, out)
	}()
	collected := make([]string, 0, len(values))
	for value := range out {
		collected = append(collected, value)
	}
	wg.Wait()
	return collected, <-errCh
}

type RouteRegistry struct {
	mu     sync.Mutex
	routes map[string]*runtimekit.BuiltRoute
}

func NewRouteRegistry() *RouteRegistry {
	return &RouteRegistry{routes: make(map[string]*runtimekit.BuiltRoute)}
}

func (r *RouteRegistry) Register(builder *runtimekit.RouteBuilder, name string, targets []string) error {
	route, err := builder.Build(name, targets)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.routes[name] = route
	r.mu.Unlock()
	return nil
}

func (r *RouteRegistry) Get(name string) (*runtimekit.BuiltRoute, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	route, ok := r.routes[name]
	return route, ok
}

func processEndpoint(pool *runtimekit.PermitPool, endpoint string) error {
	permit, err := pool.Acquire()
	if err != nil {
		return err
	}
	defer permit.Close()
	if endpoint == "" {
		return errors.New("empty endpoint")
	}
	return nil
}

func ProcessBatch(pool *runtimekit.PermitPool, endpoints []string) error {
	for _, endpoint := range endpoints {
		// Delegate per-endpoint acquire+release to processEndpoint: its defer
		// runs on each call's return, so a permit is released as soon as that
		// endpoint is done. A defer placed directly in this loop body would
		// instead survive the whole batch, holding every permit until this
		// function returns and exhausting the pool mid-batch.
		if err := processEndpoint(pool, endpoint); err != nil {
			return err
		}
	}
	return nil
}

type RetryCoordinator struct {
	store      *runtimekit.VersionStore
	mu         sync.Mutex
	effectKeys map[string]struct{}
}

func NewRetryCoordinator(store *runtimekit.VersionStore) *RetryCoordinator {
	return &RetryCoordinator{store: store, effectKeys: make(map[string]struct{})}
}

func (c *RetryCoordinator) applyEffect(key string) {
	c.mu.Lock()
	c.effectKeys[key] = struct{}{}
	c.mu.Unlock()
}

func (c *RetryCoordinator) CompleteRetry(operationKey string) {
	c.applyEffect(operationKey)
	c.store.Update(runtimekit.VersionedState{Version: 2, Status: "success"})
}

func (c *RetryCoordinator) LateFirstAttempt(operationKey string) {
	c.applyEffect(operationKey)
	c.store.Update(runtimekit.VersionedState{Version: 1, Status: "running"})
}

func (c *RetryCoordinator) EffectCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.effectKeys)
}

type AsyncIdentityLogger struct {
	pool *runtimekit.RequestPool
}

func NewAsyncIdentityLogger(pool *runtimekit.RequestPool) *AsyncIdentityLogger {
	return &AsyncIdentityLogger{pool: pool}
}

func (l *AsyncIdentityLogger) Begin(identity string, gate <-chan struct{}) (<-chan string, func()) {
	state := l.pool.Get()
	state.Identity = identity
	identitySnapshot := state.Identity
	result := make(chan string, 1)
	go func() {
		<-gate
		result <- identitySnapshot
	}()
	return result, func() { l.pool.Put(state) }
}

type TransactionResult struct {
	Status string
	Error  error
}

func CommitAndPublish(store *runtimekit.TxStore, publisher *runtimekit.Publisher) TransactionResult {
	tx := store.Begin()
	tx.Write()
	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return TransactionResult{Status: "failed", Error: err}
	}
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		err = publisher.Publish()
		if err == nil {
			return TransactionResult{Status: "success"}
		}
	}
	return TransactionResult{Status: "committed_event_pending", Error: err}
}
