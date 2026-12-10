package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abjelosevic88/pocket-homelab-bookshelf/internal/store"
)

const setupURL = "https://ai.example.com/settings/app-defaults#api-key"

type aiCall struct {
	kind       string
	background bool
}

// fakePocketAI answers like Pocket AI 0.155: background requests need the
// person's API key (hasKey), the rest run on the subscription. Cover requests
// fail so the test never goes looking for covers on the internet.
func fakePocketAI(t *testing.T, h *shelfHarness, hasKey *atomic.Bool) (calls func() []aiCall, reset func()) {
	t.Helper()
	var mu sync.Mutex
	var got []aiCall
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/inference/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []any{}, "api_key": hasKey.Load(), "setup_url": setupURL})
			return
		}
		var in struct {
			System     string `json:"system"`
			Prompt     string `json:"prompt"`
			Background bool   `json:"background"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		kind, answer := "summary", `{"status":"ok","summary":{"en":"A boy on a desert planet."}}`
		switch {
		case strings.Contains(in.System, "book characters"):
			kind, answer = "characters", `{"kind":"fiction","characters":{"en":[{"name":"Paul","role":"main","description":"A duke's son."}]}}`
		case strings.Contains(in.System, "book editions"):
			kind = "cover"
		case strings.Contains(in.Prompt, "which series"):
			kind, answer = "facts", `{"books":[]}`
		}
		mu.Lock()
		got = append(got, aiCall{kind, in.Background})
		mu.Unlock()
		if in.Background && !hasKey.Load() {
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "Automatic requests need an Anthropic API key.", "code": "api_key_required", "setup_url": setupURL})
			return
		}
		if kind == "cover" {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":"no covers today"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"text": answer, "model": "sonnet"})
	}))
	t.Cleanup(srv.Close)
	h.aiOn = true
	h.linkToken = func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "pcx_ai", "url": srv.URL})
	}
	return func() []aiCall {
			mu.Lock()
			defer mu.Unlock()
			return append([]aiCall(nil), got...)
		}, func() {
			mu.Lock()
			got = nil
			mu.Unlock()
		}
}

func (h *shelfHarness) waitCovers() {
	h.t.Helper()
	for i := 0; i < 200; i++ {
		h.s.covers.mu.Lock()
		running := h.s.covers.running
		h.s.covers.mu.Unlock()
		if !running {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.t.Fatal("cover lookup still running")
}

func TestAutomaticAIWaitsForAPIKey(t *testing.T) {
	h := newShelfHarness(t)
	var hasKey atomic.Bool
	calls, resetCalls := fakePocketAI(t, h, &hasKey)
	ctx := context.Background()
	if err := h.st.SaveAISettings(ctx, h.ana.ID, store.AISettings{AIProvider: "pocket"}); err != nil {
		t.Fatal(err)
	}
	var dune struct{ Book store.Book }
	h.json(h.anaTok, "POST", "/books", map[string]any{"title": "Dune", "authors": "Frank Herbert"}, &dune)
	id := dune.Book.ID

	// The worker's first request is refused: the run stops, nothing counts as failed.
	h.s.writeMissingCharacters(ctx)
	h.s.writeMissingSummaries(ctx)
	if got := calls(); len(got) != 1 || got[0] != (aiCall{"characters", true}) {
		t.Fatalf("calls: %+v", got)
	}
	cw := &h.s.chars
	cw.mu.Lock()
	if len(cw.retryAt[h.ana.ID]) != 0 || cw.lastError[h.ana.ID] != "" || cw.paused[h.ana.ID] {
		t.Errorf("refusal counted as a failure: retry %v, error %q", cw.retryAt[h.ana.ID], cw.lastError[h.ana.ID])
	}
	cw.mu.Unlock()
	if _, waiting := h.s.summaries.retryAt[id]; waiting {
		t.Error("summary backed off")
	}
	if left, _ := h.st.BooksWithoutAIFacts(ctx, h.ana.ID); len(left) != 1 {
		t.Errorf("facts marked as asked: %d left", len(left))
	}

	// The person is told, with the way to a key.
	var settings struct {
		AutoKey *struct {
			Needed   bool   `json:"needed"`
			SetupURL string `json:"setup_url"`
		} `json:"auto_key"`
	}
	h.s.forgetKeyState(h.ana.ID) // ask Pocket AI's model list, not the refusal
	h.json(h.anaTok, "GET", "/settings/ai", nil, &settings)
	if settings.AutoKey == nil || !settings.AutoKey.Needed || settings.AutoKey.SetupURL != setupURL {
		t.Fatalf("settings: %+v", settings.AutoKey)
	}
	for _, path := range []string{"characters", "summary"} {
		var book struct {
			KeyNotice *struct {
				SetupURL string `json:"setup_url"`
			} `json:"key_notice"`
		}
		h.json(h.anaTok, "GET", fmt.Sprintf("/books/%d/%s", id, path), nil, &book)
		if book.KeyNotice == nil || book.KeyNotice.SetupURL != setupURL {
			t.Errorf("%s: no notice", path)
		}
	}
	var bobSettings map[string]any
	h.json(h.bobTok, "GET", "/books", nil, nil)
	if h.json(h.bobTok, "GET", "/characters/status", nil, &bobSettings); bobSettings["key_notice"] != nil {
		t.Error("Bob sees Ana's notice")
	}

	// While the key is missing the next run asks nothing, covers included,
	// and no cover-less book is marked as tried.
	resetCalls()
	h.s.writeMissingCharacters(ctx)
	h.s.writeMissingSummaries(ctx)
	h.s.findMissingCovers(ctx, h.ana.ID)
	h.waitCovers()
	if got := calls(); len(got) != 0 {
		t.Fatalf("asked while waiting for a key: %+v", got)
	}
	// Without a notice yet, an automatic cover lookup is refused and leaves the book due.
	h.s.autoOK(h.ana.ID)
	h.s.findMissingCovers(ctx, h.ana.ID)
	h.waitCovers()
	if got := calls(); len(got) != 1 || got[0] != (aiCall{"cover", true}) {
		t.Fatalf("cover calls: %+v", got)
	}
	h.s.summaries.mu.Lock()
	_, tried := h.s.summaries.coverTried[id]
	h.s.summaries.mu.Unlock()
	if tried || h.s.keyNoticeFor(h.ana.ID) == nil {
		t.Fatalf("refused cover lookup: tried %v, notice %v", tried, h.s.keyNoticeFor(h.ana.ID))
	}

	// The person's own click still runs, unmarked.
	resetCalls()
	h.do(h.anaTok, "GET", fmt.Sprintf("/books/%d/covers/ai", id), nil)
	if got := calls(); len(got) != 1 || got[0] != (aiCall{"cover", false}) {
		t.Fatalf("picker: %+v", got)
	}

	// A key is added: "Write missing now" picks it up, everything is written, the notice goes.
	hasKey.Store(true)
	resetCalls()
	if code, _ := h.do(h.anaTok, "POST", "/characters/run", nil); code != 202 {
		t.Fatalf("run: %d", code)
	}
	h.s.writeMissingCharacters(ctx)
	h.s.writeMissingSummaries(ctx)
	h.waitCovers()
	kinds := map[string]bool{}
	for _, c := range calls() {
		kinds[c.kind] = true
		if !c.background {
			t.Errorf("automatic %s request not marked background", c.kind)
		}
	}
	if !kinds["characters"] || !kinds["summary"] || !kinds["facts"] {
		t.Errorf("written: %v", kinds)
	}
	if cs, _ := h.st.Characters(ctx, h.ana.ID, id); cs["en"].Status != "ok" {
		t.Errorf("characters: %+v", cs)
	}
	if n := h.s.keyNoticeFor(h.ana.ID); n != nil {
		t.Errorf("notice kept: %+v", n)
	}
	settings.AutoKey = nil
	if h.json(h.anaTok, "GET", "/settings/ai", nil, &settings); settings.AutoKey != nil {
		t.Errorf("settings still ask for a key: %+v", settings.AutoKey)
	}
}

// An app with its own OpenAI key has nothing to do with Pocket AI's API key.
func TestOpenAIKeyNeedsNoNotice(t *testing.T) {
	h := newShelfHarness(t)
	ctx := context.Background()
	if err := h.st.SaveAISettings(ctx, h.ana.ID, store.AISettings{AIProvider: "openai", OpenAIKey: "sk-test"}); err != nil {
		t.Fatal(err)
	}
	if oa := h.s.autoAI(ctx, h.ana.ID); oa == nil || oa.Pocket != nil {
		t.Fatalf("autoAI: %+v", oa)
	}
	var settings map[string]any
	if h.json(h.anaTok, "GET", "/settings/ai", nil, &settings); settings["auto_key"] != nil {
		t.Errorf("auto_key: %v", settings["auto_key"])
	}
}
