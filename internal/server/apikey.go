package server

// Work the app does by itself (characters, summaries and facts for new books,
// covers looked up after an import or sync) is marked as background for
// Pocket AI. A Claude subscription is for the person's own use, so Pocket AI
// runs background requests only on the person's Anthropic API key and refuses
// them without one. Then the app stops its automatic AI work for that person
// (no book counts as failed or tried), remembers a notice to show, and waits
// until Pocket AI says a key is there. Things the person presses (the AI cover
// picker, "Find missing covers") are not marked and still use their
// subscription.

import (
	"context"
	"sync"
	"time"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"

	"github.com/abjelosevic88/pocket-homelab-bookshelf/internal/ai"
)

// keyNotice: Pocket AI refused this person's automatic work for want of an API key.
type keyNotice struct {
	Message  string    `json:"message"`
	SetupURL string    `json:"setup_url"`
	At       time.Time `json:"at"`
}

type keyState struct {
	hasKey   bool
	setupURL string
	at       time.Time
}

type keyNotices struct {
	mu     sync.Mutex
	notice map[int64]keyNotice
	models map[int64]keyState // what Pocket AI last said about the person's key
}

const keyStateTTL = 3 * time.Minute

// autoAI is openAI for automatic work: Pocket AI requests are marked background.
func (s *Server) autoAI(ctx context.Context, uid int64) *ai.OpenAI {
	oa := s.openAI(ctx, uid)
	if oa != nil {
		oa.Pocket = oa.Pocket.Background()
	}
	return oa
}

// autoRefused records a notice when err is Pocket AI asking for an API key.
func (s *Server) autoRefused(uid int64, err error) bool {
	e, ok := core.IsAPIKeyRequired(err)
	if !ok {
		return false
	}
	k := &s.keys
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.notice == nil {
		k.notice = map[int64]keyNotice{}
		k.models = map[int64]keyState{}
	}
	if _, had := k.notice[uid]; !had {
		s.log.Info("automatic AI work waits for an Anthropic API key in Pocket AI", "user", uid)
	}
	k.notice[uid] = keyNotice{Message: e.Message, SetupURL: e.SetupURL, At: time.Now()}
	k.models[uid] = keyState{hasKey: false, setupURL: e.SetupURL, at: time.Now()}
	return true
}

// autoOK clears the notice: an automatic request went through.
func (s *Server) autoOK(uid int64) {
	k := &s.keys
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, had := k.notice[uid]; had {
		delete(k.notice, uid)
		delete(k.models, uid)
	}
}

func (s *Server) keyNoticeFor(uid int64) *keyNotice {
	k := &s.keys
	k.mu.Lock()
	defer k.mu.Unlock()
	if n, ok := k.notice[uid]; ok {
		return &n
	}
	return nil
}

// forgetKeyState makes the next check ask Pocket AI again (settings saved, "write now").
func (s *Server) forgetKeyState(uid int64) {
	k := &s.keys
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.models, uid)
}

// pocketKey asks Pocket AI (at most every few minutes) whether the person has
// an Anthropic API key there; ok is false when it could not tell.
func (s *Server) pocketKey(ctx context.Context, uid int64, c *core.InferenceClient) (has bool, setupURL string, ok bool) {
	if c == nil {
		return false, "", false
	}
	k := &s.keys
	k.mu.Lock()
	st, cached := k.models[uid]
	k.mu.Unlock()
	if cached && time.Since(st.at) < keyStateTTL {
		return st.hasKey, st.setupURL, true
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	m, err := c.Models(ctx)
	if err != nil {
		return false, "", false
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.models == nil {
		k.notice = map[int64]keyNotice{}
		k.models = map[int64]keyState{}
	}
	k.models[uid] = keyState{hasKey: m.APIKey, setupURL: m.SetupURL, at: time.Now()}
	if m.APIKey {
		delete(k.notice, uid)
	}
	return m.APIKey, m.SetupURL, true
}

// autoWaits reports whether the person's automatic AI work waits for an API
// key: only after Pocket AI refused once, and until it says a key is there.
func (s *Server) autoWaits(ctx context.Context, uid int64, oa *ai.OpenAI) bool {
	if oa == nil {
		return true
	}
	if oa.Pocket == nil { // their own OpenAI key: nothing to wait for
		s.autoOK(uid)
		return false
	}
	if s.keyNoticeFor(uid) == nil {
		return false
	}
	has, _, ok := s.pocketKey(ctx, uid, oa.Pocket)
	if !ok {
		return false // Pocket AI did not answer: try, the request will say
	}
	return !has
}

// keySetup is what Settings shows about automatic work: nil when nothing is needed.
func (s *Server) keySetup(ctx context.Context, uid int64, status core.AIStatus) map[string]any {
	if status.Selected != "pocket" || !status.Ready {
		return nil
	}
	oa := s.openAI(ctx, uid)
	if oa == nil || oa.Pocket == nil {
		return nil
	}
	has, url, ok := s.pocketKey(ctx, uid, oa.Pocket)
	if !ok {
		if n := s.keyNoticeFor(uid); n != nil {
			return map[string]any{"needed": true, "setup_url": n.SetupURL}
		}
		return nil
	}
	if has {
		return nil
	}
	return map[string]any{"needed": true, "setup_url": url}
}

// bookKeyNotice is the notice a book page shows where AI text is missing.
func (s *Server) bookKeyNotice(uid int64) map[string]any {
	n := s.keyNoticeFor(uid)
	if n == nil {
		return nil
	}
	return map[string]any{"message": n.Message, "setup_url": n.SetupURL}
}
