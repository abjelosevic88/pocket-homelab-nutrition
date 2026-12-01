package server

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
)

// The pocket:records contract (docs/records.md in pocket-homelab-core): Bob's
// diary, cut down to the listed fields; never Alice's, never a note; the
// scope reaches this route and nothing else. POCKET_RECORDS_FIXTURE=<file>
// writes the answer (test data only) for Pocket Insights' fixture.
func TestRecordsContract(t *testing.T) {
	a := newMoveApp(t)
	const secret = "SECRET-NOTE-kept-in-the-app"
	a.expect(201, a.alice, "POST", "/api/v1/entries", map[string]any{"name": "Alice's cake", "kcal": 350, "meal": "snacks", "date": "2026-11-20"})
	oats := a.expect(201, a.bob, "POST", "/api/v1/foods", map[string]any{"name": "Rolled oats", "brand": "Mills", "unit": "g", "kcal": 370, "protein": 13,
		"carbs": 60, "fat": 7, "fiber": 10, "sugar": 1, "sat_fat": 1.2, "sodium": 5, "notes": secret})
	a.expect(201, a.bob, "POST", "/api/v1/entries", map[string]any{"food_id": num(oats, "id"), "amount": 80, "meal": "breakfast", "date": "2026-11-20", "note": secret})
	a.expect(201, a.bob, "POST", "/api/v1/entries", map[string]any{"name": "Burek", "kcal": 620, "protein": 18, "carbs": 52, "fat": 38, "meal": "lunch", "date": "2026-11-21", "note": secret})

	code, body := a.moveRaw("pcx_bob_records", "GET", core.RecordsPath, "", nil)
	if code != 200 {
		t.Fatalf("records → %d %s", code, body)
	}
	var out struct {
		Format   string `json:"format"`
		Filtered bool   `json:"filtered"`
		Meta     struct {
			App           string `json:"app"`
			SchemaVersion string `json:"schema_version"`
		} `json:"meta"`
		Changes []struct {
			Kind   string         `json:"kind"`
			Record map[string]any `json:"record"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if out.Format != "pocket-records/1" || out.Meta.SchemaVersion != "1" || !out.Filtered || out.Meta.App != "pocket-nutrition" || len(out.Changes) != 2 {
		t.Fatalf("answer: %s", body)
	}
	seen := map[string]bool{}
	for _, c := range out.Changes {
		for _, p := range core.RecordPaths(c.Record) {
			seen[c.Kind+"."+p] = true
		}
	}
	for _, k := range records.Kinds {
		for _, f := range k.Fields {
			if !seen[k.Kind+"."+f] {
				t.Errorf("%s.%s is listed but in no record", k.Kind, f)
			}
		}
	}
	if e := out.Changes[0].Record; e["name"] != "Rolled oats" || e["brand"] != "Mills" || e["kcal"] != 296.0 || e["meal"] != "breakfast" {
		t.Fatalf("oats: %v", e)
	}
	for _, bad := range []string{secret, "Alice", "note"} {
		if strings.Contains(string(body), bad) {
			t.Errorf("the answer carries %q", bad)
		}
	}

	// the scope reaches this route and nothing else; move:export does not reach it
	for _, c := range []struct {
		tok, method, path string
		want              int
	}{
		{"pcx_bob_records", "GET", "/api/v1/export.json", 403},
		{"pcx_bob_records", "GET", core.PortablePath, 403},
		{"pcx_bob_records", "GET", "/api/v1/entries", 403},
		{"pcx_bob_out", "GET", core.RecordsPath, 403},
		{"pcx_bob_read", "GET", core.RecordsPath, 403},
	} {
		if code, b := a.moveRaw(c.tok, c.method, c.path, "", nil); code != c.want {
			t.Errorf("%s %s %s → %d, want %d (%s)", c.tok, c.method, c.path, code, c.want, b)
		}
	}

	if p := os.Getenv("POCKET_RECORDS_FIXTURE"); p != "" {
		var pretty any
		_ = json.Unmarshal(body, &pretty)
		b, _ := json.MarshalIndent(pretty, "", " ")
		if err := os.WriteFile(p, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
