package server

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/abjelosevic88/pocket-homelab-bookshelf/internal/store"
	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
)

// The listed-fields route (pocket:records): Ana's books and reads with only
// the listed fields, nothing of Bob's, no review, note, description or quote,
// and a pocket:records token reaches this route and nothing else.
func TestRecordsContract(t *testing.T) {
	h := newShelfHarness(t)
	ctx := context.Background()
	dune := &store.Book{UserID: h.ana.ID, Title: "Dune", Subtitle: "Deluxe Edition", Authors: "Frank Herbert", ISBN13: "9780441172719", ISBN10: "0441172717",
		Pages: 612, Published: "1965", Publisher: "Chilton Books", Language: "en", Format: "paperback", Tags: "sci-fi, classics",
		Series: "Dune", SeriesNo: "1", Status: store.StatusRead, Rating: 4.5, Favorite: true, CurrentPage: 612,
		Description: "SECRET-DESCRIPTION", Review: "SECRET-REVIEW", PlanNote: "SECRET-PLAN-NOTE"}
	if err := h.st.CreateBook(ctx, dune, "2026-10-02", "2026-11-20"); err != nil {
		t.Fatal(err)
	}
	hobbit := &store.Book{UserID: h.ana.ID, Title: "The Hobbit", Authors: "J.R.R. Tolkien", Pages: 310, Status: store.StatusReading, CurrentPage: 120, Format: "ebook"}
	if err := h.st.CreateBook(ctx, hobbit, "2026-11-25", ""); err != nil {
		t.Fatal(err)
	}
	circe := &store.Book{UserID: h.ana.ID, Title: "Circe", Authors: "Madeline Miller", Pages: 393, Status: store.StatusAbandoned}
	if err := h.st.CreateBook(ctx, circe, "2026-09-01", "2026-09-15"); err != nil {
		t.Fatal(err)
	}
	if err := h.st.CreateQuote(ctx, h.ana.ID, &store.Quote{BookID: dune.ID, Text: "SECRET-QUOTE fear is the mind-killer", Note: "SECRET-QUOTE-NOTE"}); err != nil {
		t.Fatal(err)
	}
	if err := h.st.SetAudiobookLink(ctx, h.ana.ID, libKey(42), dune.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.st.CreateBook(ctx, &store.Book{UserID: h.bob.ID, Title: "Bob Only Book", Authors: "Bob Writer", Status: store.StatusRead}, "", "2026-01-01"); err != nil {
		t.Fatal(err)
	}

	code, raw := h.do("pcx_rec_ana", "GET", "/pocket/records", nil)
	if code != 200 {
		t.Fatalf("records: %d %s", code, raw)
	}
	if p := os.Getenv("BOOKSHELF_RECORDS_FIXTURE"); p != "" {
		_ = os.WriteFile(p, raw, 0o644)
	}
	var out struct {
		Format   string         `json:"format"`
		Filtered bool           `json:"filtered"`
		Meta     map[string]any `json:"meta"`
		Changes  []struct {
			Kind   string         `json:"kind"`
			ID     string         `json:"id"`
			Record map[string]any `json:"record"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.Format != "pocket-records/1" || !out.Filtered || out.Meta["schema_version"] != "1" || out.Meta["app"] != "pocket-bookshelf" {
		t.Fatalf("answer %s", raw)
	}
	contract := h.s.records().Contract()
	seen := map[string]map[string]bool{}
	count := map[string]int{}
	for _, c := range out.Changes {
		if seen[c.Kind] == nil {
			seen[c.Kind] = map[string]bool{}
		}
		count[c.Kind]++
		for _, p := range core.RecordPaths(c.Record) {
			seen[c.Kind][p] = true
		}
	}
	if count["book"] != 3 || count["read"] != 3 {
		t.Fatalf("counts %v: %s", count, raw)
	}
	for kind, fields := range contract {
		for _, f := range fields {
			if !seen[kind][f] {
				t.Errorf("%s.%s is listed but in no record", kind, f)
			}
		}
	}
	for _, bad := range []string{"Bob Only Book", "Bob Writer", "SECRET", "fear is the mind-killer", "review", "description", "plan_note", "cover", "user_id"} {
		if strings.Contains(string(raw), bad) {
			t.Errorf("the answer carries %q: %s", bad, raw)
		}
	}

	// pocket:records reaches the route and nothing else
	for _, p := range []string{"/export.json", "/export.csv", "/books", "/settings", "/pocket/search?q=dune"} {
		if code, _ := h.do("pcx_rec_ana", "GET", p, nil); code != 403 {
			t.Errorf("pocket:records GET %s = %d, want 403", p, code)
		}
	}
	// move:export does not reach the records route
	if code, _ := h.do("pcx_move_ana_out", "GET", "/pocket/records", nil); code != 403 {
		t.Errorf("move:export GET /pocket/records = %d, want 403", code)
	}
	// the person's own session reads it too, scoped to them
	if code, raw := h.do(h.bobTok, "GET", "/pocket/records", nil); code != 200 || !strings.Contains(string(raw), "Bob Only Book") || strings.Contains(string(raw), "Dune") {
		t.Errorf("bob's own records: %d %s", code, raw)
	}
}
