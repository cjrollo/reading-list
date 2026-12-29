package library

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Store saves and loads a user's library. Every method takes the user's ID, so
// that one user can never reach another user's entries.
type Store interface {
	Entries(ctx context.Context, userID string, f Filter) ([]Entry, error)
	Entry(ctx context.Context, userID, entryID string) (Entry, error)
	AddEntries(ctx context.Context, userID string, entries []NewEntry) ([]string, error)
	// UpdateEntry loads the entry, passes it to change, and saves the result,
	// all in one transaction. bookEdited says whether change edited the book.
	UpdateEntry(ctx context.Context, userID, entryID string, change func(*Entry) (bookEdited bool, err error)) error
	DeleteEntry(ctx context.Context, userID, entryID string) error
	// Rerank passes the ranked entry IDs to order and saves the order it returns.
	Rerank(ctx context.Context, userID string, order func(ids []string) ([]string, error)) error

	Labels(ctx context.Context, userID string, kind LabelKind) ([]Label, error)
	AddLabel(ctx context.Context, userID string, kind LabelKind, name string) (Label, error)
	RenameLabel(ctx context.Context, userID string, kind LabelKind, id, name string) (Label, error)
	DeleteLabel(ctx context.Context, userID string, kind LabelKind, id string) error
}

// Service applies the reading list's rules on top of a Store.
type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) Entries(ctx context.Context, userID string, f Filter) ([]Entry, error) {
	if f.Status != "" && !f.Status.Valid() {
		return nil, invalid("Status must be to_read, reading or read.")
	}
	return s.store.Entries(ctx, userID, f)
}

func (s *Service) Entry(ctx context.Context, userID, id string) (Entry, error) {
	return s.store.Entry(ctx, userID, id)
}

// Add puts one book on a list. It returns ErrDuplicate when the book is already
// on one of the user's lists.
func (s *Service) Add(ctx context.Context, userID string, n NewEntry) (Entry, error) {
	added, _, err := s.AddMany(ctx, userID, []NewEntry{n})
	if err != nil {
		return Entry{}, err
	}
	if len(added) == 0 {
		return Entry{}, ErrDuplicate
	}
	return added[0], nil
}

// AddMany puts several books on lists, all or none. Books that are already on a
// list, or repeated in the request, are skipped and returned by title.
func (s *Service) AddMany(ctx context.Context, userID string, items []NewEntry) (added []Entry, skipped []string, err error) {
	existing, err := s.store.Entries(ctx, userID, Filter{})
	if err != nil {
		return nil, nil, err
	}
	known := NewMatcher(existing)
	var fresh []NewEntry
	for _, n := range items {
		if err := n.clean(); err != nil {
			return nil, nil, err
		}
		if known.Find(n.Book) != nil {
			skipped = append(skipped, n.Book.Title)
			continue
		}
		known.Add(Entry{Book: n.Book, Status: n.Status})
		fresh = append(fresh, n)
	}
	if len(fresh) == 0 {
		return nil, skipped, nil
	}
	ids, err := s.store.AddEntries(ctx, userID, fresh)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range ids {
		e, err := s.store.Entry(ctx, userID, id)
		if err != nil {
			return nil, nil, err
		}
		added = append(added, e)
	}
	return added, skipped, nil
}

func (n *NewEntry) clean() error {
	if err := n.Book.Clean(); err != nil {
		return err
	}
	if n.Status == "" {
		n.Status = ToRead
		if n.DateRead != nil {
			n.Status = Read
		}
	}
	e := Entry{Status: n.Status, RecommendedBy: n.RecommendedBy, SourceLink: n.SourceLink, DateRead: n.DateRead, Rating: n.Rating,
		Notes: n.Notes, Genres: n.Genres, Tags: n.Tags}
	if err := e.clean(); err != nil {
		return err
	}
	n.RecommendedBy, n.SourceLink, n.Notes, n.Genres, n.Tags = e.RecommendedBy, e.SourceLink, e.Notes, e.Genres, e.Tags
	return nil
}

// clean checks the user's own details on an entry.
func (e *Entry) clean() error {
	if !e.Status.Valid() {
		return invalid("Status must be to_read, reading or read.")
	}
	if e.DateRead != nil {
		if _, err := time.Parse(time.DateOnly, *e.DateRead); err != nil {
			return invalid("Date read must be a date, such as 2026-12-29.")
		}
		if e.Status != Read {
			return invalid("Only a book on the Read list can have a date read.")
		}
	}
	if e.Rating != nil && (*e.Rating < 1 || *e.Rating > 5) {
		return invalid("A rating must be from 1 to 5.")
	}
	e.RecommendedBy = strings.TrimSpace(e.RecommendedBy)
	if utf8.RuneCountInString(e.RecommendedBy) > maxShort {
		return invalid("The source of a recommendation can be at most %d characters.", maxShort)
	}
	link, err := CleanLink(e.SourceLink)
	if err != nil {
		return err
	}
	e.SourceLink = link
	if utf8.RuneCountInString(e.Notes) > maxNotes {
		return invalid("Notes can be at most %d characters.", maxNotes)
	}
	e.Genres, e.Tags = CleanNames(e.Genres), CleanNames(e.Tags)
	for _, name := range slices.Concat(e.Genres, e.Tags) {
		if err := checkLabel(name); err != nil {
			return err
		}
	}
	return nil
}

// Update changes an entry. Setting a date read moves the book to the Read list,
// and moving a book off the Read list clears its date read.
func (s *Service) Update(ctx context.Context, userID, id string, c EntryChange) (Entry, error) {
	err := s.store.UpdateEntry(ctx, userID, id, func(e *Entry) (bool, error) {
		return c.apply(e)
	})
	if err != nil {
		return Entry{}, err
	}
	return s.store.Entry(ctx, userID, id)
}

func (c EntryChange) apply(e *Entry) (bookEdited bool, err error) {
	if c.Book != nil {
		b := *c.Book
		if err := b.Clean(); err != nil {
			return false, err
		}
		e.Book, bookEdited = b, true
	}
	if c.RecommendedBy != nil {
		e.RecommendedBy = *c.RecommendedBy
	}
	if c.SourceLink != nil {
		e.SourceLink = *c.SourceLink
	}
	if c.Rating.Set {
		e.Rating = c.Rating.Value
	}
	if c.Notes != nil {
		e.Notes = *c.Notes
	}
	if c.Genres != nil {
		e.Genres = *c.Genres
	}
	if c.Tags != nil {
		e.Tags = *c.Tags
	}
	if c.Status != nil {
		e.Status = *c.Status
		if e.Status != Read {
			e.DateRead = nil
		}
	}
	if c.DateRead.Set {
		e.DateRead = c.DateRead.Value
		if e.DateRead != nil && c.Status == nil {
			e.Status = Read
		}
	}
	return bookEdited, e.clean()
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.store.DeleteEntry(ctx, userID, id)
}

// Move places a ranked book directly after another one, or at the top when
// after is nil. Naming a neighbour, not a position number, keeps the result
// right even if the list changed since the user last saw it.
func (s *Service) Move(ctx context.Context, userID, id string, after *string) error {
	return s.store.Rerank(ctx, userID, func(ids []string) ([]string, error) {
		return PlaceAfter(ids, id, after)
	})
}

// PlaceAfter returns ids with id moved directly after the given one, or to the
// front when after is nil.
func PlaceAfter(ids []string, id string, after *string) ([]string, error) {
	if !slices.Contains(ids, id) {
		return nil, ErrNotFound
	}
	if after != nil && *after == id {
		return nil, invalid("A book can't be placed after itself.")
	}
	out := slices.DeleteFunc(slices.Clone(ids), func(x string) bool { return x == id })
	at := 0
	if after != nil {
		i := slices.Index(out, *after)
		if i < 0 {
			return nil, invalid("The book to place this one after isn't on the To read list.")
		}
		at = i + 1
	}
	return slices.Insert(out, at, id), nil
}

func (s *Service) Labels(ctx context.Context, userID string, kind LabelKind) ([]Label, error) {
	return s.store.Labels(ctx, userID, kind)
}

func (s *Service) AddLabel(ctx context.Context, userID string, kind LabelKind, name string) (Label, error) {
	name = strings.Join(strings.Fields(name), " ")
	if err := checkLabel(name); err != nil {
		return Label{}, err
	}
	return s.store.AddLabel(ctx, userID, kind, name)
}

func (s *Service) RenameLabel(ctx context.Context, userID string, kind LabelKind, id, name string) (Label, error) {
	name = strings.Join(strings.Fields(name), " ")
	if err := checkLabel(name); err != nil {
		return Label{}, err
	}
	return s.store.RenameLabel(ctx, userID, kind, id, name)
}

func (s *Service) DeleteLabel(ctx context.Context, userID string, kind LabelKind, id string) error {
	return s.store.DeleteLabel(ctx, userID, kind, id)
}

func checkLabel(name string) error {
	if name == "" {
		return invalid("A genre or tag needs a name.")
	}
	if utf8.RuneCountInString(name) > 60 {
		return invalid("A genre or tag can be at most 60 characters.")
	}
	return nil
}

// Matcher finds books that are already on a user's lists. Two books match when
// they share an ISBN or a work at the source, or have the same title and first
// author, so a different edition of a listed book still counts as a match.
type Matcher struct{ byKey map[string]*Entry }

func NewMatcher(entries []Entry) *Matcher {
	m := &Matcher{byKey: map[string]*Entry{}}
	for _, e := range entries {
		m.Add(e)
	}
	return m
}

func (m *Matcher) Add(e Entry) {
	for _, k := range matchKeys(e.Book) {
		if _, taken := m.byKey[k]; !taken {
			m.byKey[k] = &e
		}
	}
}

func (m *Matcher) Find(b Book) *Entry {
	for _, k := range matchKeys(b) {
		if e := m.byKey[k]; e != nil {
			return e
		}
	}
	return nil
}

func matchKeys(b Book) []string {
	var keys []string
	if b.ISBN13 != "" {
		keys = append(keys, "isbn:"+b.ISBN13)
	}
	if b.SourceWorkID != "" {
		keys = append(keys, "work:"+b.Source+":"+b.SourceWorkID)
	}
	author := ""
	if len(b.Authors) > 0 {
		author = b.Authors[0]
	}
	return append(keys, "title:"+MatchText(b.Title)+"|"+MatchText(author))
}

// MatchText reduces text to lower-case letters and digits, without a leading
// article, so that small differences in punctuation don't prevent a match.
func MatchText(s string) string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '’'
	})
	if len(words) > 1 && (words[0] == "the" || words[0] == "a" || words[0] == "an") {
		words = words[1:]
	}
	return strings.NewReplacer("'", "", "’", "").Replace(strings.Join(words, " "))
}
