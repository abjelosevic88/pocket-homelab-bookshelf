package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/abjelosevic88/pocket-homelab-bookshelf/internal/store"
	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
)

// Listed fields only (docs/records.md in pocket-homelab-core): GET
// /api/v1/pocket/records under its own link scope, pocket:records. A reader
// that analyses (Pocket Insights) gets each book's title, authors, status,
// dates, rating and pages, and each read's dates: never the review, the plan
// note, the description, quotes, characters, chats or covers.

// recordBook is a book as the records route lists it (cut down again by the
// SDK to the kind's Fields).
type recordBook struct {
	ID            int64    `json:"id"`
	Title         string   `json:"title"`
	Subtitle      string   `json:"subtitle"`
	Authors       string   `json:"authors"`
	ISBN13        string   `json:"isbn13"`
	ISBN10        string   `json:"isbn10"`
	Pages         int      `json:"pages"`
	Published     string   `json:"published"`
	Publisher     string   `json:"publisher"`
	Language      string   `json:"language"`
	Format        string   `json:"format"`
	Tags          []string `json:"tags"`
	Series        string   `json:"series"`
	SeriesNo      string   `json:"series_no"`
	Status        string   `json:"status"`
	Rating        float64  `json:"rating"`
	Favorite      bool     `json:"favorite"`
	CurrentPage   int      `json:"current_page"`
	StartedOn     string   `json:"started_on"`
	FinishedOn    string   `json:"finished_on"`
	ReadCount     int      `json:"read_count"`
	QuoteCount    int      `json:"quote_count"`
	LibraryBookID int64    `json:"library_book_id"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
	// never listed (kept here only so the contract test proves the cut)
	Review string `json:"review"`
}

// recordsLink answers which link requests reach the route and the manifest
// offer (neither depends on a server).
var recordsLink = &core.Records{}

// records is the route of one server: the person's books and reads.
func (s *Server) records() *core.Records {
	return &core.Records{
		Schema: "1",
		Meta: func(r *http.Request) (map[string]any, error) {
			return map[string]any{"app": "pocket-bookshelf", "version": Version}, nil
		},
		Kinds: []core.RecordKind{
			{
				Kind: "book",
				Fields: []string{"id", "title", "subtitle", "authors", "isbn13", "isbn10", "pages", "published", "publisher", "language", "format",
					"tags[]", "series", "series_no", "status", "rating", "favorite", "current_page", "started_on", "finished_on", "read_count",
					"quote_count", "library_book_id", "created_at", "updated_at"},
				List: func(r *http.Request) (map[string]any, error) { return s.recordBooks(r) },
			},
			{
				Kind:   "read",
				Fields: []string{"id", "book_id", "started_on", "finished_on", "abandoned", "created_at"},
				List:   func(r *http.Request) (map[string]any, error) { return s.recordReads(r) },
			},
		},
	}
}

func (s *Server) recordBooks(r *http.Request) (map[string]any, error) {
	uid := me(r)
	books, err := s.store.ListBooks(r.Context(), store.BookFilter{UserID: uid, Sort: "added"})
	if err != nil {
		return nil, err
	}
	links, err := s.store.LibraryBooks(r.Context(), uid)
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(books))
	for _, b := range books {
		tags := []string{}
		for _, t := range strings.Split(b.Tags, ",") {
			if t = strings.TrimSpace(t); t != "" {
				tags = append(tags, t)
			}
		}
		out[strconv.FormatInt(b.ID, 10)] = recordBook{ID: b.ID, Title: b.Title, Subtitle: b.Subtitle, Authors: b.Authors, ISBN13: b.ISBN13, ISBN10: b.ISBN10,
			Pages: b.Pages, Published: b.Published, Publisher: b.Publisher, Language: b.Language, Format: b.Format, Tags: tags,
			Series: b.Series, SeriesNo: b.SeriesNo, Status: b.Status, Rating: b.Rating, Favorite: b.Favorite, CurrentPage: b.CurrentPage,
			StartedOn: b.StartedOn, FinishedOn: b.FinishedOn, ReadCount: b.ReadCount, QuoteCount: b.QuoteCount, LibraryBookID: links[b.ID],
			CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt, Review: b.Review}
	}
	return out, nil
}

func (s *Server) recordReads(r *http.Request) (map[string]any, error) {
	reads, err := s.store.AllReads(r.Context(), me(r))
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(reads))
	for _, rd := range reads {
		out[strconv.FormatInt(rd.ID, 10)] = rd
	}
	return out, nil
}
