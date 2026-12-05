package hub

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/piqab/nkt/internal/auth"
	"github.com/piqab/nkt/internal/msgs"
	"github.com/piqab/nkt/internal/store"
)

// Experimental features ("About" card): a hub-wide flag list for
// features that are not yet stable. Every shipped feature is stable
// today, so the struct is empty and the card stays hidden; the whole
// mechanism (KV value + history, admin-only GET/PUT /hub/experimental,
// audit, export via store.ExportedSettingKeys) is kept for future
// features. To introduce one: add a bool field here, a label and a
// description to web i18n (about.exp.<key> / about.expDesc.<key>) and
// the key to KEYS in ExperimentalCard.tsx — the card with its
// diff/history modal comes back on its own.
//
// A flag may only hide UI (the feature itself keeps working) or also
// gate its API — the handler then checks s.experimental(ctx).<Field>
// and answers 403 while the flag is off. That choice belongs to the
// future feature; the mechanism imposes neither. Old saved values with
// retired fields are harmless: json.Unmarshal ignores unknown fields.

const (
	experimentalKey        = "ui.experimental"
	experimentalHistoryKey = "ui.experimental.history"
)

// Experimental — the current flag list (empty: nothing experimental).
type Experimental struct{}

type experimentalVersion struct {
	TS     string       `json:"ts"`
	Author string       `json:"author,omitempty"`
	Value  Experimental `json:"value"`
}

// experimental — the saved setting; unset or unreadable — empty list.
func (s *Server) experimental(ctx context.Context) Experimental {
	var e Experimental
	if raw, ok, err := s.db.KVGet(ctx, experimentalKey); err == nil && ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &e)
	}
	return e
}

func (s *Server) experimentalState(ctx context.Context) map[string]any {
	var hist []experimentalVersion
	if raw, ok, _ := s.db.KVGet(ctx, experimentalHistoryKey); ok {
		_ = json.Unmarshal([]byte(raw), &hist)
	}
	if hist == nil {
		hist = []experimentalVersion{}
	}
	return map[string]any{"value": s.experimental(ctx), "history": hist}
}

// handleExperimentalGet — GET /hub/experimental.
func (s *Server) handleExperimentalGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.experimentalState(r.Context()))
}

// handleExperimentalSet — PUT /hub/experimental (admin); the previous
// value goes to history. With an empty flag list any body decodes to
// the same empty value, so the call is a no-op — exactly what an old
// client toggling retired flags should get.
func (s *Server) handleExperimentalSet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if u, ok := auth.UserFromContext(ctx); !ok || !u.IsAdmin() {
		writeError(w, http.StatusForbidden, msgs.Tc(ctx, "auth.adminOnly"))
		return
	}
	var next Experimental
	if err := decodeJSON(r, &next); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	prev := s.experimental(ctx)
	if prev != next {
		user := auth.Username(ctx)
		var hist []experimentalVersion
		if raw, ok, _ := s.db.KVGet(ctx, experimentalHistoryKey); ok {
			_ = json.Unmarshal([]byte(raw), &hist)
		}
		hist = append([]experimentalVersion{{TS: store.Now(), Author: user, Value: prev}}, hist...)
		if len(hist) > 50 {
			hist = hist[:50]
		}
		rawH, _ := json.Marshal(hist)
		rawV, _ := json.Marshal(next)
		if err := s.db.KVSet(ctx, experimentalHistoryKey, string(rawH)); err != nil {
			writeErr(w, r, http.StatusInternalServerError, err)
			return
		}
		if err := s.db.KVSet(ctx, experimentalKey, string(rawV)); err != nil {
			writeErr(w, r, http.StatusInternalServerError, err)
			return
		}
		s.db.Audit(ctx, user, "ui.experimental", string(rawV), "ok", map[string]any{"from": prev})
	}
	writeJSON(w, http.StatusOK, s.experimentalState(ctx))
}
