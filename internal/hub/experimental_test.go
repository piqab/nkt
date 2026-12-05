package hub

import (
	"context"
	"testing"
)

// The flag list is empty: every shipped feature is stable, the card in
// "About" stays hidden. The mechanism is kept for future features, and
// old saved values with retired fields must be ignored, not break the
// read.
func TestExperimentalDefaults(t *testing.T) {
	srv, _, _ := localFixtureHub(t)
	ctx := context.Background()
	if e := srv.experimental(ctx); e != (Experimental{}) {
		t.Fatalf("defaults: %+v", e)
	}
	_ = srv.db.KVSet(ctx, experimentalKey, `{"map":true,"clusters":false,"assistant":true,"mcp":true}`)
	if e := srv.experimental(ctx); e != (Experimental{}) {
		t.Fatalf("retired fields must be ignored: %+v", e)
	}
	st := srv.experimentalState(ctx)
	if v, ok := st["value"].(Experimental); !ok || v != (Experimental{}) {
		t.Fatalf("state value: %+v", st["value"])
	}
}
