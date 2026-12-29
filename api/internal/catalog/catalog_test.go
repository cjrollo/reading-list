package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"golang.org/x/time/rate"

	"github.com/cjrollo/reading-list/api/internal/catalog/catalogtest"
	"github.com/cjrollo/reading-list/api/internal/library"
)

type memoryCache map[string][]byte

func (m memoryCache) CacheGet(_ context.Context, key string, _ time.Duration) ([]byte, bool) {
	v, ok := m[key]
	return v, ok
}
func (m memoryCache) CachePut(_ context.Context, key string, v []byte) error { m[key] = v; return nil }

// stub is a source that gives fixed answers and counts how often it is asked.
type stub struct {
	name    string
	matches []Match
	err     error
	asked   int
}

func (s *stub) Name() string { return s.name }
func (s *stub) Search(context.Context, Query) ([]Match, error) {
	s.asked++
	return s.matches, s.err
}

func openLibrary(t *testing.T) *OpenLibrary {
	t.Helper()
	srv := httptest.NewServer(catalogtest.OpenLibrary())
	t.Cleanup(srv.Close)
	ol := NewOpenLibrary(srv.URL, "")
	ol.client.limiter.SetLimit(rate.Inf)
	return ol
}

func TestOpenLibrarySearch(t *testing.T) {
	ol := openLibrary(t)
	got, err := ol.Search(t.Context(), Query{Title: "The Left Hand of Darkness"})
	if err != nil || len(got) != 3 {
		t.Fatalf("got %d matches, %v", len(got), err)
	}
	b := got[0].Book
	want := library.Book{Title: "The Left Hand of Darkness", Authors: []string{"Ursula K. Le Guin"}, Publisher: "Ace",
		FirstPublished: "1969", EditionPublished: "March 15, 1987", ISBN13: "9780441478125", ISBN10: "0441478123",
		CoverURL: "https://covers.openlibrary.org/b/id/284550-M.jpg", Source: "openlibrary",
		SourceWorkID: "OL59800W", SourceEditionID: "OL7525849M"}
	g, _ := json.Marshal(b)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Errorf("got  %s\nwant %s", g, w)
	}
	if got, err := ol.Search(t.Context(), Query{Title: "Piranesi", Author: "Clarke"}); err != nil || len(got) != 2 {
		t.Errorf("with an author: %d matches, %v", len(got), err)
	}
	if got, err := ol.Search(t.Context(), Query{Title: "978-1-5266-2241-9"}); err != nil || len(got) != 1 || got[0].Book.Title != "Piranesi" {
		t.Errorf("by ISBN: %+v, %v", got, err)
	}
	if got, err := ol.Search(t.Context(), Query{Title: "?!"}); err != nil || len(got) != 0 {
		t.Errorf("punctuation only: %+v, %v", got, err)
	}
}

func TestOpenLibraryEditions(t *testing.T) {
	got, err := openLibrary(t).Editions(t.Context(), "OL59800W")
	if err != nil {
		t.Fatal(err)
	}
	var isbns []string
	for _, e := range got {
		isbns = append(isbns, e.Book.ISBN13)
	}
	// English and newest first; the editions without an ISBN are left out.
	want := []string{"9781399638319", "9780441478125", "9780356029474", "9788445077542", "9782266014632", "9782253021490"}
	if !slices.Equal(isbns, want) {
		t.Errorf("got %v; want %v", isbns, want)
	}
	if got[1].Book.Pages == nil || *got[1].Book.Pages != 304 {
		t.Error("pages are missing")
	}
}

func TestSolrWords(t *testing.T) {
	if got := solrWords(`Don't (Look) AND title:* "Now" – É`); got != "don't look and title now é" {
		t.Errorf("got %q", got)
	}
}

func match(title, author, isbn, publisher string) Match {
	return Match{Subjects: []string{"Fiction"}, Book: library.Book{Title: title, Authors: []string{author}, ISBN13: isbn,
		Publisher: publisher, CoverURL: "https://example.com/c.jpg"}}
}

func TestCatalogAsksOnlyWhenNeeded(t *testing.T) {
	full := []Match{match("A", "X", "1", "P"), match("B", "Y", "2", "P"), match("C", "Z", "3", "P")}
	free, second := &stub{name: "free", matches: full}, &stub{name: "second"}
	if _, err := New(memoryCache{}, free, second).Search(t.Context(), Query{Title: "a"}); err != nil {
		t.Fatal(err)
	}
	if second.asked != 0 {
		t.Error("the second source was asked although nothing was missing")
	}
}

func TestCatalogFillsGaps(t *testing.T) {
	pages := 320
	gap := match("Pachinko", "Min Jin Lee", "9780000000001", "")
	fill := match("Pachinko", "Min Jin Lee", "9780000000001", "Grand Central")
	fill.Book.Pages = &pages
	other := match("Pachinko", "Min Jin Lee", "9780000000002", "Someone else")
	free, second := &stub{name: "free", matches: []Match{gap}}, &stub{name: "second", matches: []Match{other, fill, match("Free Food", "Min Jin Lee", "3", "P")}}
	got, err := New(memoryCache{}, free, second).Search(t.Context(), Query{Title: "Pachinko"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d matches; want the book and one more: %+v", len(got), got)
	}
	if b := got[0].Book; b.Publisher != "Grand Central" || b.Pages == nil {
		t.Errorf("the gap wasn't filled from the same edition: %+v", b)
	}
}

func TestCatalogFailures(t *testing.T) {
	down, up := &stub{name: "down", err: errors.New("no")}, &stub{name: "up", matches: []Match{match("A", "X", "1", "P")}}
	if got, err := New(memoryCache{}, down, up).Search(t.Context(), Query{Title: "a"}); err != nil || len(got) != 1 {
		t.Errorf("one source down: %v, %v", got, err)
	}
	if _, err := New(memoryCache{}, down).Search(t.Context(), Query{Title: "a"}); !errors.Is(err, ErrUnavailable) {
		t.Errorf("all sources down: %v", err)
	}
}

func TestCatalogCaches(t *testing.T) {
	s := &stub{name: "s", matches: []Match{match("A", "X", "1", "P")}}
	c := New(memoryCache{}, s)
	for range 3 {
		if _, err := c.Search(t.Context(), Query{Title: "The A"}); err != nil {
			t.Fatal(err)
		}
	}
	if s.asked != 1 {
		t.Errorf("asked %d times", s.asked)
	}
}

func TestGoogleBooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Goog-Api-Key") != "k" || r.URL.Query().Get("q") != `intitle:"Dune" inauthor:"Herbert"` {
			t.Errorf("unexpected request: %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"g1","volumeInfo":{"title":"Dune","authors":["Frank Herbert"],"publisher":"Penguin",
			"publishedDate":"2005-08-02","pageCount":528,"categories":["Fiction"],"imageLinks":{"thumbnail":"http://books.google.com/x"},
			"industryIdentifiers":[{"type":"ISBN_10","identifier":"0441013597"},{"type":"OTHER","identifier":"UOM:1"}]}}]}`))
	}))
	defer srv.Close()
	got, err := NewGoogleBooks(srv.URL, "k").Search(t.Context(), Query{Title: "Dune", Author: "Herbert"})
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
	b := got[0].Book
	if b.ISBN13 != "9780441013593" || b.FirstPublished != "" || b.CoverURL != "https://books.google.com/x" || *b.Pages != 528 {
		t.Errorf("got %+v", b)
	}
}

func TestISBNdb(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "k" {
			t.Error("the key is missing")
		}
		if r.URL.Path != "/books/Dune" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"total":1,"books":[{"title":"Dune","isbn13":"9780441013593","authors":["Herbert, Frank"],"publisher":"Ace","pages":528}]}`))
	}))
	defer srv.Close()
	db := NewISBNdb(srv.URL, "k")
	got, err := db.Search(t.Context(), Query{Title: "Dune"})
	if err != nil || len(got) != 1 || got[0].Book.Authors[0] != "Frank Herbert" {
		t.Errorf("got %+v, %v", got, err)
	}
	db.client.limiter.SetLimit(rate.Inf)
	if got, err := db.Search(t.Context(), Query{Title: "Nothing"}); err != nil || len(got) != 0 {
		t.Errorf("an unknown book: %+v, %v", got, err)
	}
}

func TestGenresFor(t *testing.T) {
	ol := openLibrary(t)
	for title, want := range map[string][]string{
		"The Left Hand of Darkness": {"Science Fiction"},
		"Piranesi":                  {"Fantasy"},
		"Braiding Sweetgrass":       {"Science & Nature"},
		"Thinking Fast and Slow":    {"Psychology & Self-Help"},
		"Pachinko":                  {"Historical Fiction", "General Fiction"},
		"Gaudy Night":               {"Mystery & Crime"},
		"The Power Broker":          {"History"},
	} {
		found, err := ol.Search(t.Context(), Query{Title: title})
		if err != nil || len(found) == 0 {
			t.Fatal(title, err)
		}
		if got := GenresFor(found[0].Subjects); !slices.Equal(got, want) {
			t.Errorf("%s: got %q; want %q", title, got, want)
		}
	}
	for want, subjects := range map[string][]string{
		"General Fiction": {"Fiction"},
		"Art & Design":    {"Art, modern"},
		"":                {"Department stores", "Hearts"},
	} {
		got := GenresFor(subjects)
		if want == "" && len(got) != 0 || want != "" && !slices.Equal(got, []string{want}) {
			t.Errorf("%q: got %q; want %q", subjects, got, want)
		}
	}
}

func TestPreferISBN(t *testing.T) {
	// One edition can carry the ISBNs of several bindings.
	raw := []string{"9781399638319", "0441478123", "978-0-441-47812-5"}
	for _, wanted := range []string{"9780441478125", "0441478123"} {
		if a, b := pickISBNs(preferISBN(raw, wanted)); a != "9780441478125" || b != "0441478123" {
			t.Errorf("asked for %s, got %s and %s", wanted, a, b)
		}
	}
	if a, _ := pickISBNs(preferISBN(raw, "")); a != "9781399638319" {
		t.Errorf("without a wanted ISBN, got %s", a)
	}
}
