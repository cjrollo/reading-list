// Package catalogtest stands in for the book sources in tests. Its answers were
// recorded from Open Library in December 2026.
package catalogtest

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

//go:embed openlibrary_books.json
var booksJSON []byte

//go:embed openlibrary_editions_OL59800W.json
var editionsJSON []byte

type doc struct {
	Key        string   `json:"key"`
	Title      string   `json:"title"`
	AuthorName []string `json:"author_name"`
	Editions   struct {
		Docs []struct {
			ISBN []string `json:"isbn"`
		} `json:"docs"`
	} `json:"editions"`
}

var (
	titleWords  = regexp.MustCompile(`title:\(([^)]*)\)`)
	authorWords = regexp.MustCompile(`author:\(([^)]*)\)`)
	isbnQuery   = regexp.MustCompile(`isbn:([0-9X]+)`)
)

// OpenLibrary answers like openlibrary.org, for the books in the recording. A
// search for "unavailable" fails, to show what happens when the source is down.
func OpenLibrary() http.Handler {
	var recorded struct {
		Docs []json.RawMessage `json:"docs"`
	}
	if err := json.Unmarshal(booksJSON, &recorded); err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /search.json", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if strings.Contains(q, "unavailable") {
			http.Error(w, "down for maintenance", http.StatusServiceUnavailable)
			return
		}
		docs := []json.RawMessage{}
		for _, raw := range recorded.Docs {
			var d doc
			if err := json.Unmarshal(raw, &d); err != nil {
				panic(err)
			}
			if matches(q, d) {
				docs = append(docs, raw)
			}
		}
		writeJSON(w, map[string]any{"docs": docs})
	})
	mux.HandleFunc("GET /works/{id}/editions.json", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "OL59800W" {
			writeJSON(w, map[string]any{"entries": []any{}})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(editionsJSON)
	})
	return mux
}

func matches(q string, d doc) bool {
	if m := isbnQuery.FindStringSubmatch(q); m != nil {
		return slices.ContainsFunc(d.Editions.Docs[0].ISBN, func(i string) bool { return i == m[1] })
	}
	title := titleWords.FindStringSubmatch(q)
	if title == nil || !containsWords(d.Title, title[1]) {
		return false
	}
	author := authorWords.FindStringSubmatch(q)
	return author == nil || containsWords(strings.Join(d.AuthorName, " "), author[1])
}

func containsWords(text, words string) bool {
	text = strings.ToLower(text)
	for _, w := range strings.Fields(words) {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
