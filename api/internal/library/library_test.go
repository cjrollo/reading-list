package library

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestPlaceAfter(t *testing.T) {
	ids := []string{"a", "b", "c", "d"}
	tests := []struct {
		name  string
		id    string
		after *string
		want  []string
	}{
		{"to the top", "c", nil, []string{"c", "a", "b", "d"}},
		{"down", "a", ptr("c"), []string{"b", "c", "a", "d"}},
		{"up", "d", ptr("a"), []string{"a", "d", "b", "c"}},
		{"to the bottom", "b", ptr("d"), []string{"a", "c", "d", "b"}},
		{"where it already is", "b", ptr("a"), []string{"a", "b", "c", "d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PlaceAfter(ids, tt.id, tt.after)
			if err != nil || !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tt.want)
			}
		})
	}
	if _, err := PlaceAfter(ids, "x", nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown book: got %v", err)
	}
	var inv *InvalidError
	if _, err := PlaceAfter(ids, "a", ptr("a")); !errors.As(err, &inv) {
		t.Errorf("after itself: got %v", err)
	}
	if _, err := PlaceAfter(ids, "a", ptr("x")); !errors.As(err, &inv) {
		t.Errorf("after an unknown book: got %v", err)
	}
	if !slices.Equal(ids, []string{"a", "b", "c", "d"}) {
		t.Errorf("the input was changed: %v", ids)
	}
}

func TestEntryChange(t *testing.T) {
	tests := []struct {
		name       string
		start      Entry
		body       string
		wantStatus Status
		wantDate   *string
		wantErr    bool
	}{
		{"a date read moves the book to Read", Entry{Status: Reading}, `{"dateRead":"2026-12-01"}`, Read, ptr("2026-12-01"), false},
		{"finishing without a date", Entry{Status: Reading}, `{"status":"read"}`, Read, nil, false},
		{"leaving Read clears the date", Entry{Status: Read, DateRead: ptr("2026-12-01")}, `{"status":"reading"}`, Reading, nil, false},
		{"clearing the date stays on Read", Entry{Status: Read, DateRead: ptr("2026-12-01")}, `{"dateRead":null}`, Read, nil, false},
		{"other changes keep the date", Entry{Status: Read, DateRead: ptr("2026-12-01")}, `{"notes":"Good"}`, Read, ptr("2026-12-01"), false},
		{"a date on another list", Entry{Status: ToRead}, `{"status":"reading","dateRead":"2026-12-01"}`, "", nil, true},
		{"not a date", Entry{Status: ToRead}, `{"dateRead":"yesterday"}`, "", nil, true},
		{"rating too high", Entry{Status: Read}, `{"rating":6}`, "", nil, true},
		{"unknown status", Entry{Status: Read}, `{"status":"lost"}`, "", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c EntryChange
			if err := json.Unmarshal([]byte(tt.body), &c); err != nil {
				t.Fatal(err)
			}
			e := tt.start
			_, err := c.apply(&e)
			if tt.wantErr {
				var inv *InvalidError
				if !errors.As(err, &inv) {
					t.Fatalf("got %v; want an InvalidError", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if e.Status != tt.wantStatus || (e.DateRead == nil) != (tt.wantDate == nil) ||
				(e.DateRead != nil && *e.DateRead != *tt.wantDate) {
				t.Errorf("got %v %v", e.Status, e.DateRead)
			}
		})
	}
}

func TestNormalizeISBN(t *testing.T) {
	for in, want := range map[string]string{
		"978-0-441-47812-5": "9780441478125",
		"0-441-47812-3":     "0441478123",
		"155546064x":        "155546064X",
		"9780441478126":     "",
		"0441478124":        "",
		"X441478123":        "",
		"12345":             "",
		"not an isbn":       "",
	} {
		if got := NormalizeISBN(in); got != want {
			t.Errorf("NormalizeISBN(%q) = %q; want %q", in, got, want)
		}
	}
	if got := ISBN10To13("0441478123"); got != "9780441478125" {
		t.Errorf("ISBN10To13 = %q", got)
	}
}

func TestBookClean(t *testing.T) {
	b := Book{Title: "  Piranesi ", Authors: []string{"Susanna  Clarke", "", "susanna clarke"}, ISBN10: "1-5266-2241-6"}
	if err := b.Clean(); err != nil {
		t.Fatal(err)
	}
	if b.Title != "Piranesi" || !slices.Equal(b.Authors, []string{"Susanna Clarke"}) || b.ISBN13 != "9781526622419" {
		t.Errorf("got %+v", b)
	}
	for name, bad := range map[string]Book{
		"no title":     {Title: " "},
		"bad ISBN":     {Title: "x", ISBN13: "9780000000000"},
		"unsafe cover": {Title: "x", CoverURL: "javascript:alert(1)"},
		"no pages":     {Title: "x", Pages: ptr(0)},
	} {
		if err := bad.Clean(); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestMatcher(t *testing.T) {
	m := NewMatcher([]Entry{{Status: Read, Book: Book{Title: "The Left Hand of Darkness", Authors: []string{"Ursula K. Le Guin"},
		ISBN13: "9780441478125", Source: "openlibrary", SourceWorkID: "OL59800W"}}})
	for name, b := range map[string]Book{
		"same ISBN":             {Title: "Left Hand", ISBN13: "9780441478125"},
		"another edition":       {Title: "La main gauche de la nuit", Source: "openlibrary", SourceWorkID: "OL59800W"},
		"same title and author": {Title: "Left hand of darkness", Authors: []string{"Ursula K Le Guin"}},
	} {
		if m.Find(b) == nil {
			t.Errorf("%s: no match", name)
		}
	}
	if m.Find(Book{Title: "The Left Hand of Darkness", Authors: []string{"Harold Bloom"}}) != nil {
		t.Error("a different author's book matched")
	}
}
