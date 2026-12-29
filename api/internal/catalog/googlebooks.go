package catalog

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

// GoogleBooks is the Google Books API. It needs a key.
type GoogleBooks struct {
	base   string
	client *client
}

func NewGoogleBooks(base, key string) *GoogleBooks {
	// The key goes in a header, not the address, to keep it out of logs.
	return &GoogleBooks{base: base, client: newClient(5, http.Header{"X-Goog-Api-Key": {key}})}
}

func (g *GoogleBooks) Name() string { return "googlebooks" }

type gbVolumes struct {
	Items []struct {
		ID         string `json:"id"`
		VolumeInfo struct {
			Title         string   `json:"title"`
			Subtitle      string   `json:"subtitle"`
			Authors       []string `json:"authors"`
			Publisher     string   `json:"publisher"`
			PublishedDate string   `json:"publishedDate"`
			PageCount     int      `json:"pageCount"`
			Categories    []string `json:"categories"`
			Identifiers   []struct {
				Identifier string `json:"identifier"`
			} `json:"industryIdentifiers"`
			ImageLinks struct {
				Thumbnail string `json:"thumbnail"`
			} `json:"imageLinks"`
		} `json:"volumeInfo"`
	} `json:"items"`
}

func (g *GoogleBooks) Search(ctx context.Context, q Query) ([]Match, error) {
	query := "isbn:" + q.ISBN()
	if q.ISBN() == "" {
		query = `intitle:"` + strings.ReplaceAll(q.Title, `"`, " ") + `"`
		if q.Author != "" {
			query += ` inauthor:"` + strings.ReplaceAll(q.Author, `"`, " ") + `"`
		}
	}
	var res gbVolumes
	params := url.Values{"q": {query}, "maxResults": {"10"}, "printType": {"books"}, "langRestrict": {"en"}}
	if err := g.client.get(ctx, g.base+"/books/v1/volumes?"+params.Encode(), &res); err != nil {
		return nil, err
	}
	var out []Match
	for _, item := range res.Items {
		v := item.VolumeInfo
		if v.Title == "" {
			continue
		}
		m := Match{Subjects: v.Categories}
		b := &m.Book
		b.Title, b.Subtitle, b.Authors = v.Title, v.Subtitle, v.Authors
		// Google gives this edition's date, not when the book first appeared.
		b.Publisher, b.EditionPublished = v.Publisher, v.PublishedDate
		b.Source, b.SourceEditionID = g.Name(), item.ID
		b.CoverURL = strings.Replace(v.ImageLinks.Thumbnail, "http://", "https://", 1)
		if v.PageCount > 0 {
			b.Pages = &v.PageCount
		}
		var isbns []string
		for _, id := range v.Identifiers {
			isbns = append(isbns, id.Identifier)
		}
		b.ISBN13, b.ISBN10 = pickISBNs(isbns)
		out = append(out, m)
	}
	return out, nil
}
