package catalog

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// OpenLibrary is https://openlibrary.org, a free catalog that needs no key.
type OpenLibrary struct {
	base   string
	client *client
}

// NewOpenLibrary uses the contact email, if there is one, to identify the app.
// Open Library allows identified apps 3 requests a second, and others 1.
func NewOpenLibrary(base, contactEmail string) *OpenLibrary {
	agent, perSecond := "ReadingListApp/1.0", 1
	if contactEmail != "" {
		agent, perSecond = agent+" ("+contactEmail+")", 3
	}
	return &OpenLibrary{base: base, client: newClient(perSecond, http.Header{"User-Agent": {agent}})}
}

func (o *OpenLibrary) Name() string { return "openlibrary" }

type olSearch struct {
	Docs []struct {
		Key              string   `json:"key"`
		Title            string   `json:"title"`
		Subtitle         string   `json:"subtitle"`
		AuthorName       []string `json:"author_name"`
		FirstPublishYear int      `json:"first_publish_year"`
		CoverID          int      `json:"cover_i"`
		EditionCount     int      `json:"edition_count"`
		Subject          []string `json:"subject"`
		Editions         struct {
			Docs []struct {
				Key         string   `json:"key"`
				Title       string   `json:"title"`
				Subtitle    string   `json:"subtitle"`
				ISBN        []string `json:"isbn"`
				Publisher   []string `json:"publisher"`
				PublishDate []string `json:"publish_date"`
				CoverID     int      `json:"cover_i"`
			} `json:"docs"`
		} `json:"editions"`
	} `json:"docs"`
}

const olFields = "key,title,subtitle,author_name,first_publish_year,cover_i,edition_count,subject,editions," +
	"editions.key,editions.title,editions.subtitle,editions.isbn,editions.publisher,editions.publish_date,editions.cover_i"

func (o *OpenLibrary) Search(ctx context.Context, q Query) ([]Match, error) {
	if isbn := q.ISBN(); isbn != "" {
		return o.search(ctx, "isbn:"+isbn, isbn)
	}
	words := solrWords(q.Title)
	if words == "" {
		return nil, nil
	}
	query := "title:(" + words + ")"
	if a := solrWords(q.Author); a != "" {
		query += " author:(" + a + ")"
	}
	// Asking for any ISBN makes Open Library show an edition that has one. Old
	// books may have none, so without results, ask again without it.
	for _, narrowing := range []string{" isbn:*", ""} {
		matches, err := o.search(ctx, query+narrowing, "")
		if err != nil || len(matches) > 0 {
			return matches, err
		}
	}
	return nil, nil
}

// search takes the ISBN that was asked for, if any, because an edition can have
// several and the answer must show that one.
func (o *OpenLibrary) search(ctx context.Context, query, isbn string) ([]Match, error) {
	var res olSearch
	params := url.Values{"q": {query}, "limit": {"10"}, "lang": {"en"}, "fields": {olFields}}
	if err := o.client.get(ctx, o.base+"/search.json?"+params.Encode(), &res); err != nil {
		return nil, err
	}
	var out []Match
	for _, d := range res.Docs {
		m := Match{Subjects: d.Subject, EditionCount: d.EditionCount}
		b := &m.Book
		b.Title, b.Subtitle, b.Authors = d.Title, d.Subtitle, d.AuthorName
		b.Source, b.SourceWorkID = o.Name(), strings.TrimPrefix(d.Key, "/works/")
		if d.FirstPublishYear > 0 {
			b.FirstPublished = fmt.Sprint(d.FirstPublishYear)
		}
		cover := d.CoverID
		if len(d.Editions.Docs) > 0 {
			e := d.Editions.Docs[0]
			b.SourceEditionID = strings.TrimPrefix(e.Key, "/books/")
			b.Publisher, b.EditionPublished = first(e.Publisher), first(e.PublishDate)
			b.ISBN13, b.ISBN10 = pickISBNs(preferISBN(e.ISBN, isbn))
			if e.CoverID > 0 {
				cover = e.CoverID
			}
			if b.Subtitle == "" {
				b.Subtitle = e.Subtitle
			}
		}
		b.CoverURL = olCover(cover)
		out = append(out, m)
	}
	return out, nil
}

type olEditions struct {
	Entries []struct {
		Key           string   `json:"key"`
		Title         string   `json:"title"`
		Subtitle      string   `json:"subtitle"`
		Publishers    []string `json:"publishers"`
		PublishDate   string   `json:"publish_date"`
		ISBN13        []string `json:"isbn_13"`
		ISBN10        []string `json:"isbn_10"`
		NumberOfPages int      `json:"number_of_pages"`
		Covers        []int    `json:"covers"`
		Languages     []struct {
			Key string `json:"key"`
		} `json:"languages"`
	} `json:"entries"`
}

var (
	olWorkID = regexp.MustCompile(`^OL\d+W$`)
	year     = regexp.MustCompile(`\b\d{4}\b`)
)

// Editions lists a work's editions that have an ISBN: English first, then those
// with no stated language, then the rest, newest first within each.
func (o *OpenLibrary) Editions(ctx context.Context, workID string) ([]Edition, error) {
	if !olWorkID.MatchString(workID) {
		return nil, nil
	}
	var res olEditions
	if err := o.client.get(ctx, o.base+"/works/"+workID+"/editions.json?limit=200", &res); err != nil {
		return nil, err
	}
	var out []Edition
	for _, e := range res.Entries {
		var ed Edition
		b := &ed.Book
		b.ISBN13, b.ISBN10 = pickISBNs(slices.Concat(e.ISBN13, e.ISBN10))
		if b.ISBN13 == "" {
			continue
		}
		b.Title, b.Subtitle, b.Authors = e.Title, e.Subtitle, []string{}
		b.Publisher, b.EditionPublished = first(e.Publishers), e.PublishDate
		b.Source, b.SourceWorkID, b.SourceEditionID = o.Name(), workID, strings.TrimPrefix(e.Key, "/books/")
		if e.NumberOfPages > 0 {
			b.Pages = &e.NumberOfPages
		}
		if len(e.Covers) > 0 {
			b.CoverURL = olCover(e.Covers[0])
		}
		if len(e.Languages) > 0 {
			ed.Language = strings.TrimPrefix(e.Languages[0].Key, "/languages/")
		}
		out = append(out, ed)
	}
	languageOrder := func(e Edition) int {
		switch e.Language {
		case "eng":
			return 0
		case "":
			return 1
		}
		return 2
	}
	slices.SortStableFunc(out, func(a, b Edition) int {
		return cmp.Or(
			cmp.Compare(languageOrder(a), languageOrder(b)),
			cmp.Compare(year.FindString(b.Book.EditionPublished), year.FindString(a.Book.EditionPublished)),
		)
	})
	return out, nil
}

func olCover(id int) string {
	if id <= 0 {
		return ""
	}
	return fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-M.jpg", id)
}

// solrWords keeps only plain lower-case words, so that nothing the user types
// is read as search syntax.
func solrWords(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) && r != '\''
	}), " ")
}
