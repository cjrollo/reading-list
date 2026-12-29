// Package catalog looks up book details. It asks Open Library first, and then
// the other sources that have a key, but only to fill what is still missing.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/cjrollo/reading-list/api/internal/library"
)

// ErrUnavailable means no source could be reached, which is different from the
// sources answering that they know no such book.
var ErrUnavailable = errors.New("no book source could be reached")

// Query is what the user knows about a book. Title may also be an ISBN.
type Query struct{ Title, Author string }

// ISBN returns the title as an ISBN, or "" when it isn't one.
func (q Query) ISBN() string { return library.NormalizeISBN(q.Title) }

// Match is one book a source found. Subjects are the source's own words.
type Match struct {
	Book         library.Book `json:"book"`
	Subjects     []string     `json:"subjects"`
	EditionCount int          `json:"editionCount"`
}

// Edition is one edition of a work that has already been found.
type Edition struct {
	Book     library.Book `json:"book"`
	Language string       `json:"language"`
}

// Source is a service that knows about books. To add one, implement this and
// list it in cmd/server.
type Source interface {
	Name() string
	Search(ctx context.Context, q Query) ([]Match, error)
}

// EditionLister is a Source that can also list a work's editions.
type EditionLister interface {
	Editions(ctx context.Context, workID string) ([]Edition, error)
}

// Cache remembers lookups, which keeps the app quick and polite to the sources.
type Cache interface {
	CacheGet(ctx context.Context, key string, maxAge time.Duration) ([]byte, bool)
	CachePut(ctx context.Context, key string, response []byte) error
}

// MaxAge is how long a lookup is reused.
const MaxAge = 30 * 24 * time.Hour

const (
	enough     = 3 // with fewer matches than this, ask the next source
	maxMatches = 10
)

// Catalog searches its sources in order.
type Catalog struct {
	sources []Source
	cache   Cache
}

func New(cache Cache, sources ...Source) *Catalog { return &Catalog{sources: sources, cache: cache} }

func (c *Catalog) SourceNames() []string {
	names := make([]string, len(c.sources))
	for i, s := range c.sources {
		names[i] = s.Name()
	}
	return names
}

// Search returns matching books, best first. It succeeds if any source answers.
func (c *Catalog) Search(ctx context.Context, q Query) ([]Match, error) {
	var found []Match
	answered := false
	for _, s := range c.sources {
		if answered && len(found) >= enough && !hasGaps(found[:enough]) {
			break
		}
		matches, err := c.searchSource(ctx, s, q)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			slog.WarnContext(ctx, "book source failed", "source", s.Name(), "error", err)
			continue
		}
		answered = true
		found = combine(found, matches)
	}
	if !answered {
		return nil, ErrUnavailable
	}
	return found[:min(len(found), maxMatches)], nil
}

func (c *Catalog) searchSource(ctx context.Context, s Source, q Query) ([]Match, error) {
	key := fmt.Sprintf("search:%s:%s|%s", s.Name(), library.MatchText(q.Title), library.MatchText(q.Author))
	return cached(ctx, c.cache, key, func() ([]Match, error) { return s.Search(ctx, q) })
}

// Editions lists the editions of a work found by the named source.
func (c *Catalog) Editions(ctx context.Context, source, workID string) ([]Edition, error) {
	for _, s := range c.sources {
		lister, ok := s.(EditionLister)
		if !ok || s.Name() != source {
			continue
		}
		editions, err := cached(ctx, c.cache, "editions:"+source+":"+workID, func() ([]Edition, error) {
			return lister.Editions(ctx, workID)
		})
		if err != nil && !errors.Is(err, library.ErrNotFound) {
			slog.WarnContext(ctx, "book source failed", "source", source, "error", err)
			return nil, ErrUnavailable
		}
		return editions, err
	}
	return nil, library.ErrNotFound
}

// cached returns a saved answer, or fetches one and saves it. Failures and
// empty answers aren't saved, so the next try asks the source again.
func cached[T any](ctx context.Context, cache Cache, key string, fetch func() ([]T, error)) ([]T, error) {
	if raw, ok := cache.CacheGet(ctx, key, MaxAge); ok {
		var v []T
		if json.Unmarshal(raw, &v) == nil {
			return v, nil
		}
	}
	v, err := fetch()
	if err != nil || len(v) == 0 {
		return v, err
	}
	if raw, err := json.Marshal(v); err == nil {
		if err := cache.CachePut(ctx, key, raw); err != nil {
			slog.WarnContext(ctx, "couldn't save a lookup", "error", err)
		}
	}
	return v, nil
}

// hasGaps reports whether any match lacks a detail another source might know.
func hasGaps(matches []Match) bool {
	for _, m := range matches {
		if m.Book.Publisher == "" || m.Book.ISBN13 == "" || m.Book.CoverURL == "" || len(m.Subjects) == 0 {
			return true
		}
	}
	return false
}

// combine fills gaps in found from more, and appends the books only more has.
func combine(found, more []Match) []Match {
	for _, m := range more {
		known := false
		for i := range found {
			f := &found[i]
			switch {
			case f.Book.ISBN13 != "" && f.Book.ISBN13 == m.Book.ISBN13:
				known = true
				fillEdition(&f.Book, m.Book)
			case sameWork(f.Book, m.Book):
				// Another edition of the same work. Its publisher and ISBN
				// would be wrong here, but its subjects are still useful.
				known = true
			default:
				continue
			}
			if len(f.Subjects) == 0 {
				f.Subjects = m.Subjects
			}
		}
		if !known {
			found = append(found, m)
		}
	}
	return found
}

func sameWork(a, b library.Book) bool {
	return library.MatchText(a.Title) == library.MatchText(b.Title) && len(a.Authors) > 0 && len(b.Authors) > 0 &&
		library.MatchText(a.Authors[0]) == library.MatchText(b.Authors[0])
}

func fillEdition(b *library.Book, from library.Book) {
	for _, f := range []struct {
		to   *string
		from string
	}{
		{&b.Subtitle, from.Subtitle}, {&b.Publisher, from.Publisher}, {&b.EditionPublished, from.EditionPublished},
		{&b.FirstPublished, from.FirstPublished}, {&b.ISBN10, from.ISBN10}, {&b.CoverURL, from.CoverURL},
	} {
		if *f.to == "" {
			*f.to = f.from
		}
	}
	if len(b.Authors) == 0 {
		b.Authors = from.Authors
	}
	if b.Pages == nil {
		b.Pages = from.Pages
	}
}

// pickISBNs returns the first valid 13-digit and 10-digit ISBNs of an edition.
func pickISBNs(raw []string) (isbn13, isbn10 string) {
	for _, r := range raw {
		n := library.NormalizeISBN(r)
		if len(n) == 13 && isbn13 == "" {
			isbn13 = n
		}
		if len(n) == 10 && isbn10 == "" {
			isbn10 = n
		}
	}
	if isbn13 == "" && isbn10 != "" {
		isbn13 = library.ISBN10To13(isbn10)
	}
	return isbn13, isbn10
}

// preferISBN puts the forms of the wanted ISBN first, if the edition has it.
func preferISBN(raw []string, wanted string) []string {
	var same, others []string
	for _, r := range raw {
		if n := library.NormalizeISBN(r); n != "" && isbn13(n) == isbn13(wanted) {
			same = append(same, r)
		} else {
			others = append(others, r)
		}
	}
	return append(same, others...)
}

func isbn13(isbn string) string {
	if len(isbn) == 10 {
		return library.ISBN10To13(isbn)
	}
	return isbn
}

func first(list []string) string {
	if len(list) == 0 {
		return ""
	}
	return strings.TrimSpace(list[0])
}
