package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/cjrollo/reading-list/api/internal/library"
)

// ISBNdb is a paid service. It stays off unless a key is set.
type ISBNdb struct {
	base   string
	client *client
}

func NewISBNdb(base, key string) *ISBNdb {
	return &ISBNdb{base: base, client: newClient(1, http.Header{"Authorization": {key}})}
}

func (i *ISBNdb) Name() string { return "isbndb" }

type isbndbBook struct {
	Title         string   `json:"title"`
	ISBN10        string   `json:"isbn10"`
	ISBN13        string   `json:"isbn13"`
	Publisher     string   `json:"publisher"`
	DatePublished string   `json:"date_published"`
	Pages         int      `json:"pages"`
	Authors       []string `json:"authors"`
	Subjects      []string `json:"subjects"`
	Image         string   `json:"image"`
}

func (i *ISBNdb) Search(ctx context.Context, q Query) ([]Match, error) {
	var books []isbndbBook
	var err error
	if isbn := q.ISBN(); isbn != "" {
		var res struct {
			Book isbndbBook `json:"book"`
		}
		err = i.client.get(ctx, i.base+"/book/"+isbn, &res)
		books = []isbndbBook{res.Book}
	} else {
		var res struct {
			Books []isbndbBook `json:"books"`
		}
		words := strings.TrimSpace(q.Title + " " + q.Author)
		err = i.client.get(ctx, i.base+"/books/"+url.PathEscape(words)+"?pageSize=10&language=en", &res)
		books = res.Books
	}
	if errors.Is(err, library.ErrNotFound) {
		return nil, nil // ISBNdb answers "no such book" with a 404
	}
	if err != nil {
		return nil, err
	}
	var out []Match
	for _, r := range books {
		if r.Title == "" {
			continue
		}
		m := Match{Subjects: r.Subjects}
		b := &m.Book
		b.Title, b.Authors, b.Publisher, b.EditionPublished = r.Title, uninvert(r.Authors), r.Publisher, r.DatePublished
		b.ISBN13, b.ISBN10 = pickISBNs([]string{r.ISBN13, r.ISBN10})
		b.Source, b.SourceEditionID = i.Name(), b.ISBN13
		if strings.HasPrefix(r.Image, "https://") {
			b.CoverURL = r.Image
		}
		if r.Pages > 0 {
			b.Pages = &r.Pages
		}
		out = append(out, m)
	}
	return out, nil
}

// uninvert turns "Le Guin, Ursula K." into "Ursula K. Le Guin".
func uninvert(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = n
		if last, rest, ok := strings.Cut(n, ", "); ok && !strings.Contains(rest, ",") {
			out[i] = rest + " " + last
		}
	}
	return out
}
