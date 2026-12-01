package server

import (
	"net/http"
	"strconv"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
	"github.com/abjelosevic88/pocket-homelab-nutrition/internal/store"
)

// records is what a reader that only analyses (Pocket Insights) may read
// under pocket:records (docs/records.md in pocket-homelab-core): the
// person's food diary, one record per thing eaten, cut down to these
// fields. Never the entries' notes or where an import came from.
var records = &core.Records{
	Schema: "1",
	Meta: func(r *http.Request) (map[string]any, error) {
		return map[string]any{"app": "pocket-nutrition", "version": Version}, nil
	},
	Kinds: []core.RecordKind{{
		Kind: "entry",
		Fields: []string{"id", "date", "meal", "food_id", "name", "brand", "qty", "serving", "amount", "unit",
			"kcal", "protein", "carbs", "fat", "fiber", "sugar", "sat_fat", "sodium", "source", "created_at", "updated_at"},
	}},
}

// recordsRoute is records bound to this server's store: the same diary as
// the export, every entry of the person's.
func (s *Server) recordsRoute() *core.Records {
	rs := *records
	rs.Kinds = append([]core.RecordKind(nil), records.Kinds...)
	rs.Kinds[0].List = func(r *http.Request) (map[string]any, error) {
		list, err := s.store.ListEntries(r.Context(), actorID(r.Context()), store.EntryFilter{})
		if err != nil {
			return nil, err
		}
		out := make(map[string]any, len(list))
		for _, e := range list {
			out[strconv.FormatInt(e.ID, 10)] = e // cut down to Fields by the SDK
		}
		return out, nil
	}
	return &rs
}
