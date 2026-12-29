package catalog

import (
	"os"
	"strings"
	"testing"
)

// TestLiveSources asks the real sources, to notice when one of them changes.
// GitHub runs it once a week; it never blocks a change.
func TestLiveSources(t *testing.T) {
	if os.Getenv("LIVE_SOURCES") == "" {
		t.Skip("LIVE_SOURCES isn't set")
	}
	ol := NewOpenLibrary("https://openlibrary.org", "")
	sources := []Source{ol}
	if key := os.Getenv("GOOGLE_BOOKS_API_KEY"); key != "" {
		sources = append(sources, NewGoogleBooks("https://www.googleapis.com", key))
	}
	if key := os.Getenv("ISBNDB_API_KEY"); key != "" {
		sources = append(sources, NewISBNdb("https://api2.isbndb.com", key))
	}
	for _, s := range sources {
		t.Run(s.Name(), func(t *testing.T) {
			found, err := s.Search(t.Context(), Query{Title: "The Left Hand of Darkness", Author: "Le Guin"})
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range found {
				if m.Book.ISBN13 != "" && m.Book.Publisher != "" && len(m.Book.Authors) > 0 && strings.Contains(m.Book.Authors[0], "Le Guin") {
					return
				}
			}
			t.Errorf("no match has an ISBN, a publisher and the author: %+v", found)
		})
	}
	editions, err := ol.Editions(t.Context(), "OL59800W")
	if err != nil || len(editions) < 10 {
		t.Errorf("got %d editions, %v", len(editions), err)
	}
}
