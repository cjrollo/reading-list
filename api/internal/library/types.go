// Package library holds the rules of the reading list: what a book and a list
// entry are, how books move between lists, and how ranking works. It knows
// nothing about HTTP or SQL.
package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Status says which of the three lists an entry is on.
type Status string

const (
	ToRead  Status = "to_read"
	Reading Status = "reading"
	Read    Status = "read"
)

func (s Status) Valid() bool { return s == ToRead || s == Reading || s == Read }

// LabelKind separates genres, which the app fills in from the book sources,
// from tags, which are entirely the user's own.
type LabelKind string

const (
	Genre LabelKind = "genre"
	Tag   LabelKind = "tag"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("already exists")
)

// InvalidError describes a request the rules don't allow, in words that can be
// shown to the user.
type InvalidError struct{ Message string }

func (e *InvalidError) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return &InvalidError{Message: fmt.Sprintf(format, args...)}
}

// Book is a set of facts about one edition of a book. FirstPublished belongs to
// the work; Publisher, EditionPublished and the ISBNs belong to the edition.
type Book struct {
	Title            string   `json:"title"`
	Subtitle         string   `json:"subtitle"`
	Authors          []string `json:"authors"`
	Publisher        string   `json:"publisher"`
	FirstPublished   string   `json:"firstPublished"`
	EditionPublished string   `json:"editionPublished"`
	ISBN13           string   `json:"isbn13"`
	ISBN10           string   `json:"isbn10"`
	Pages            *int     `json:"pages"`
	CoverURL         string   `json:"coverUrl"`
	Source           string   `json:"source"`
	SourceWorkID     string   `json:"sourceWorkId"`
	SourceEditionID  string   `json:"sourceEditionId"`
}

const (
	maxShort = 500
	maxNotes = 20000
)

// Clean trims the book's text and checks that it can be stored.
func (b *Book) Clean() error {
	for _, f := range []*string{&b.Title, &b.Subtitle, &b.Publisher, &b.FirstPublished, &b.EditionPublished,
		&b.CoverURL, &b.Source, &b.SourceWorkID, &b.SourceEditionID} {
		*f = strings.TrimSpace(*f)
		if utf8.RuneCountInString(*f) > maxShort {
			return invalid("Book details can be at most %d characters each.", maxShort)
		}
	}
	if b.Title == "" {
		return invalid("A book needs a title.")
	}
	b.Authors = CleanNames(b.Authors)
	if len(b.Authors) > 50 {
		return invalid("A book can have at most 50 authors.")
	}
	for _, a := range b.Authors {
		if utf8.RuneCountInString(a) > maxShort {
			return invalid("An author's name can be at most %d characters.", maxShort)
		}
	}
	if b.CoverURL != "" && !strings.HasPrefix(b.CoverURL, "https://") {
		return invalid("A cover link must start with https://.")
	}
	if b.Pages != nil && (*b.Pages < 1 || *b.Pages > 100000) {
		return invalid("Pages must be between 1 and 100,000.")
	}
	if b.ISBN13 != "" {
		n := NormalizeISBN(b.ISBN13)
		if len(n) != 13 {
			return invalid("%q isn't a valid 13-digit ISBN.", b.ISBN13)
		}
		b.ISBN13 = n
	}
	if b.ISBN10 != "" {
		n := NormalizeISBN(b.ISBN10)
		if len(n) != 10 {
			return invalid("%q isn't a valid 10-digit ISBN.", b.ISBN10)
		}
		b.ISBN10 = n
	}
	if b.ISBN13 == "" && b.ISBN10 != "" {
		b.ISBN13 = ISBN10To13(b.ISBN10)
	}
	return nil
}

// Entry is a book on one user's list, with that user's own details.
type Entry struct {
	ID            string    `json:"id"`
	Book          Book      `json:"book"`
	Status        Status    `json:"status"`
	Rank          *int      `json:"rank"`
	RecommendedBy string    `json:"recommendedBy"`
	SourceLink    string    `json:"sourceLink"`
	DateRead      *string   `json:"dateRead"`
	Rating        *int      `json:"rating"`
	Notes         string    `json:"notes"`
	Genres        []string  `json:"genres"`
	Tags          []string  `json:"tags"`
	AddedAt       time.Time `json:"addedAt"`
}

// NewEntry is a request to put a book on a list.
type NewEntry struct {
	Book          Book     `json:"book"`
	Status        Status   `json:"status"`
	RecommendedBy string   `json:"recommendedBy"`
	SourceLink    string   `json:"sourceLink"`
	DateRead      *string  `json:"dateRead"`
	Rating        *int     `json:"rating"`
	Notes         string   `json:"notes"`
	Genres        []string `json:"genres"`
	Tags          []string `json:"tags"`
}

// Optional tells "not sent" apart from "sent as null", so a PATCH can clear a
// value without every other request having to repeat it.
type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	return json.Unmarshal(data, &o.Value)
}

// EntryChange lists the fields to change. Fields that are nil or not set stay
// as they are.
type EntryChange struct {
	Book          *Book            `json:"book"`
	Status        *Status          `json:"status"`
	RecommendedBy *string          `json:"recommendedBy"`
	SourceLink    *string          `json:"sourceLink"`
	DateRead      Optional[string] `json:"dateRead"`
	Rating        Optional[int]    `json:"rating"`
	Notes         *string          `json:"notes"`
	Genres        *[]string        `json:"genres"`
	Tags          *[]string        `json:"tags"`
}

// Label is a genre or a tag, with the number of entries that carry it.
type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Filter narrows a listing. Empty fields don't filter.
type Filter struct {
	Status Status
	Genre  string
	Tag    string
}

// CleanNames trims names, drops empty ones, and drops repeats that differ only
// in case, keeping the first spelling.
func CleanNames(names []string) []string {
	out := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.Join(strings.Fields(n), " ")
		key := strings.ToLower(n)
		if n == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, n)
	}
	return out
}
