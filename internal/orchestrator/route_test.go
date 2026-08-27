package orchestrator

import (
	"testing"

	"apiorchestration/internal/runtimekit"
)

func TestFailedRouteBuildDoesNotPublishPartialRoute(t *testing.T) {
	registry := NewRouteRegistry()
	builder := &runtimekit.RouteBuilder{}
	badErr := registry.Register(builder, "broken", nil)
	_, leaked := registry.Get("broken")
	goodErr := registry.Register(builder, "healthy", []string{"https://service.local"})
	good, found := registry.Get("healthy")
	if badErr == nil || leaked || goodErr != nil || !found || len(good.Targets) != 1 {
		t.Fatalf("failed route build leaked a partial route or polluted the next registration")
	}
}
