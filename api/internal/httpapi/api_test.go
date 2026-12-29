package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/jackc/pgx/v5"

	api "github.com/cjrollo/reading-list/api"
	"github.com/cjrollo/reading-list/api/internal/catalog"
	"github.com/cjrollo/reading-list/api/internal/catalog/catalogtest"
	"github.com/cjrollo/reading-list/api/internal/httpapi"
	"github.com/cjrollo/reading-list/api/internal/library"
	"github.com/cjrollo/reading-list/api/internal/store"
)

// These tests send real requests to the whole API with a real PostgreSQL, and
// check every answer against openapi.yaml.

const (
	alice = "00000000-0000-0000-0000-00000000000a"
	bob   = "00000000-0000-0000-0000-00000000000b"
)

type client struct {
	t      *testing.T
	base   string
	userID string
	router routers.Router
}

func newDatabase(t *testing.T) string {
	t.Helper()
	admin := os.Getenv("TEST_DATABASE_URL")
	if admin == "" {
		t.Skip("TEST_DATABASE_URL isn't set; ./scripts/test.sh sets it")
	}
	conn, err := pgx.Connect(t.Context(), admin)
	if err != nil {
		t.Fatal(err)
	}
	name := "test_" + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(t.Context(), "DROP DATABASE IF EXISTS "+quoted+" WITH (FORCE)"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), "CREATE DATABASE "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "DROP DATABASE IF EXISTS "+quoted+" WITH (FORCE)")
		_ = conn.Close(context.Background())
	})
	cfg := conn.Config()
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.User, cfg.Password, cfg.Host, cfg.Port, name)
}

func start(t *testing.T) (*client, *client) {
	t.Helper()
	url := newDatabase(t)
	db, err := store.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	for _, id := range []string{alice, bob} {
		if err := db.EnsureUser(t.Context(), id, "Test", catalog.DefaultGenres()); err != nil {
			t.Fatal(err)
		}
	}
	books := httptest.NewServer(catalogtest.OpenLibrary())
	t.Cleanup(books.Close)
	srv := httptest.NewServer((&httpapi.API{
		Library: library.NewService(db),
		Catalog: catalog.New(db, catalog.NewOpenLibrary(books.URL, "test@example.com")),
		Genres:  db,
		User:    func(r *http.Request) (string, error) { return r.Header.Get("X-Test-User"), nil },
		Ready:   db.Ping,
		OpenAPI: api.OpenAPI,
	}).Handler())
	t.Cleanup(srv.Close)

	spec, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.Validate(t.Context()); err != nil {
		t.Fatal(err)
	}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatal(err)
	}
	c := client{t: t, base: srv.URL, router: router}
	a, b := c, c
	a.userID, b.userID = alice, bob
	return &a, &b
}

// do sends a request, checks the status and the contract, and decodes the answer.
func (c *client) do(method, path string, body any, wantStatus int, into any) {
	c.t.Helper()
	var payload []byte
	if body != nil {
		if s, ok := body.(string); ok {
			payload = []byte(s)
		} else {
			payload, _ = json.Marshal(body)
		}
	}
	req, err := http.NewRequest(method, c.base+"/api/v1"+path, bytes.NewReader(payload))
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("X-Test-User", c.userID)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	got, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, wantStatus, got)
	}

	specReq, _ := http.NewRequest(method, "/api/v1"+path, bytes.NewReader(payload))
	specReq.Header = req.Header
	route, params, err := c.router.FindRoute(specReq)
	if err != nil {
		c.t.Fatalf("%s %s isn't in openapi.yaml: %v", method, path, err)
	}
	in := &openapi3filter.RequestValidationInput{Request: specReq, PathParams: params, Route: route}
	if wantStatus < 400 {
		if err := openapi3filter.ValidateRequest(c.t.Context(), in); err != nil {
			c.t.Errorf("%s %s: the request doesn't follow openapi.yaml: %v", method, path, err)
		}
	}
	err = openapi3filter.ValidateResponse(c.t.Context(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: in, Status: res.StatusCode, Header: res.Header, Body: io.NopCloser(bytes.NewReader(got)),
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	})
	if err != nil {
		c.t.Errorf("%s %s: the answer doesn't follow openapi.yaml: %v", method, path, err)
	}
	if into != nil {
		if err := json.Unmarshal(got, into); err != nil {
			c.t.Fatal(err)
		}
	}
}

func (c *client) add(title string) library.Entry {
	c.t.Helper()
	var e library.Entry
	c.do("POST", "/entries", map[string]any{"book": map[string]any{"title": title}}, 201, &e)
	return e
}

func (c *client) list(query string) []library.Entry {
	c.t.Helper()
	var res struct{ Entries []library.Entry }
	c.do("GET", "/entries"+query, nil, 200, &res)
	return res.Entries
}

func (c *client) wantRanking(want ...string) {
	c.t.Helper()
	var got []string
	for i, e := range c.list("?status=to_read") {
		got = append(got, e.Book.Title)
		if e.Rank == nil || *e.Rank != i+1 {
			c.t.Errorf("%s has rank %v at position %d", e.Book.Title, e.Rank, i+1)
		}
	}
	if !slices.Equal(got, want) {
		c.t.Errorf("ranking is %v; want %v", got, want)
	}
}

func TestSearchAndAdd(t *testing.T) {
	c, _ := start(t)
	type matches struct {
		Matches []struct {
			Book   library.Book
			Genres []string
			OnList *struct{ ID, Status string }
		}
	}
	var found matches
	c.do("GET", "/books/search?title=the+left+hand+of+darkness", nil, 200, &found)
	m := found.Matches[0]
	if m.Book.ISBN13 != "9780441478125" || !slices.Equal(m.Genres, []string{"Science Fiction"}) || m.OnList != nil {
		t.Errorf("got %+v", m)
	}
	var e library.Entry
	c.do("POST", "/entries", map[string]any{"book": m.Book, "genres": m.Genres, "recommendedBy": "Sam", "sourceLink": "sam.example/books"}, 201, &e)
	if e.Status != library.ToRead || *e.Rank != 1 || e.RecommendedBy != "Sam" || e.SourceLink != "https://sam.example/books" || e.Book.Publisher != "Ace" {
		t.Errorf("got %+v", e)
	}
	c.do("GET", "/books/search?title=the+left+hand+of+darkness", nil, 200, &found)
	if o := found.Matches[0].OnList; o == nil || o.ID != e.ID || o.Status != "to_read" {
		t.Errorf("the search doesn't show the book is on a list: %+v", o)
	}
	c.do("POST", "/entries", map[string]any{"book": m.Book}, 409, nil)

	c.do("PATCH", "/entries/"+e.ID, `{"notes":"Good"}`, 200, &e)
	if e.SourceLink != "https://sam.example/books" {
		t.Errorf("changing the notes changed the link to %q", e.SourceLink)
	}
	c.do("PATCH", "/entries/"+e.ID, `{"sourceLink":"javascript:alert(1)"}`, 422, nil)
	c.do("PATCH", "/entries/"+e.ID, `{"sourceLink":""}`, 200, &e)
	if e.SourceLink != "" {
		t.Errorf("the link wasn't removed: %q", e.SourceLink)
	}

	var editions struct{ Editions []catalog.Edition }
	c.do("GET", "/books/editions?source=openlibrary&workId=OL59800W", nil, 200, &editions)
	if len(editions.Editions) != 6 {
		t.Errorf("got %d editions", len(editions.Editions))
	}
	c.do("GET", "/books/editions?source=nowhere&workId=1", nil, 404, nil)
	c.do("GET", "/books/search?title=unavailable", nil, 502, nil)
	c.do("GET", "/books/search?title=+", nil, 422, nil)
	c.do("GET", "/sources", nil, 200, nil)
	c.do("GET", "/health", nil, 200, nil)
}

func TestRanking(t *testing.T) {
	c, _ := start(t)
	ids := map[string]string{}
	for _, title := range []string{"A", "B", "C", "D"} {
		ids[title] = c.add(title).ID
	}
	c.wantRanking("A", "B", "C", "D")
	move := func(id string, after any, status int) {
		t.Helper()
		c.do("POST", "/entries/"+id+"/move", map[string]any{"after": after}, status, nil)
	}
	move(ids["D"], nil, 200)
	c.wantRanking("D", "A", "B", "C")
	move(ids["D"], ids["B"], 200)
	c.wantRanking("A", "B", "D", "C")
	move(ids["A"], ids["A"], 422)
	move("missing", nil, 404)
	c.do("POST", "/entries/"+ids["A"]+"/move", `{}`, 422, nil)

	// Books that leave the list don't leave gaps, and come back at the bottom.
	c.do("PATCH", "/entries/"+ids["B"], `{"status":"reading"}`, 200, nil)
	c.wantRanking("A", "D", "C")
	move(ids["B"], nil, 404)
	c.do("PATCH", "/entries/"+ids["B"], `{"status":"to_read"}`, 200, nil)
	c.wantRanking("A", "D", "C", "B")
	c.do("DELETE", "/entries/"+ids["A"], nil, 204, nil)
	c.wantRanking("D", "C", "B")
	c.do("DELETE", "/entries/"+ids["A"], nil, 404, nil)
}

func TestRankingSurvivesSimultaneousChanges(t *testing.T) {
	c, _ := start(t)
	var ids []string
	for i := range 8 {
		ids = append(ids, c.add(fmt.Sprintf("Book %d", i)).ID)
	}
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() {
			path, body := c.base+"/api/v1/entries/"+id+"/move", `{"after":null}`
			method := "POST"
			if i%4 == 3 {
				path, body, method = c.base+"/api/v1/entries/"+id, `{"status":"reading"}`, "PATCH"
			}
			req, _ := http.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("X-Test-User", c.userID)
			req.Header.Set("Content-Type", "application/json")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
			if res.StatusCode != 200 {
				t.Errorf("status %d", res.StatusCode)
			}
		})
	}
	wg.Wait()
	entries := c.list("?status=to_read")
	if len(entries) != 6 {
		t.Fatalf("%d books left", len(entries))
	}
	for i, e := range entries {
		if *e.Rank != i+1 {
			t.Errorf("rank %d at position %d", *e.Rank, i+1)
		}
	}
}

func TestFinishingABook(t *testing.T) {
	c, _ := start(t)
	id := c.add("Dune").ID
	var e library.Entry
	c.do("PATCH", "/entries/"+id, `{"dateRead":"2026-12-24","rating":5,"notes":"Sand."}`, 200, &e)
	if e.Status != library.Read || *e.DateRead != "2026-12-24" || *e.Rating != 5 || e.Rank != nil {
		t.Errorf("got %+v", e)
	}
	older := c.add("Emma").ID
	c.do("PATCH", "/entries/"+older, `{"dateRead":"2020-01-01"}`, 200, nil)
	undated := c.add("Ulysses").ID
	c.do("PATCH", "/entries/"+undated, `{"status":"read"}`, 200, nil)
	var order []string
	for _, x := range c.list("?status=read") {
		order = append(order, x.Book.Title)
	}
	if !slices.Equal(order, []string{"Dune", "Emma", "Ulysses"}) {
		t.Errorf("read order: %v", order)
	}
	e = library.Entry{}
	c.do("PATCH", "/entries/"+id, `{"rating":null,"status":"reading"}`, 200, &e)
	if e.Rating != nil || e.DateRead != nil || e.Notes != "Sand." {
		t.Errorf("got %+v", e)
	}
	c.do("PATCH", "/entries/"+id, `{"rating":9}`, 422, nil)
	c.do("PATCH", "/entries/"+id, `{"colour":"red"}`, 422, nil)
	c.do("PATCH", "/entries/missing", `{"notes":""}`, 404, nil)
	c.do("GET", "/entries?status=lost", nil, 422, nil)
}

func TestGenresAndTags(t *testing.T) {
	c, _ := start(t)
	var e library.Entry
	c.do("POST", "/entries", `{"book":{"title":"Dune"},"genres":["science fiction"],"tags":["Desert","desert "]}`, 201, &e)
	if !slices.Equal(e.Genres, []string{"Science Fiction"}) || !slices.Equal(e.Tags, []string{"Desert"}) {
		t.Errorf("got %q and %q", e.Genres, e.Tags)
	}
	c.add("Emma")
	if n := len(c.list("?tag=desert")); n != 1 {
		t.Errorf("%d entries have the tag", n)
	}

	var res struct{ Labels []library.Label }
	c.do("GET", "/genres", nil, 200, &res)
	i := slices.IndexFunc(res.Labels, func(l library.Label) bool { return l.Name == "Science Fiction" })
	if i < 0 || res.Labels[i].Count != 1 {
		t.Fatalf("got %+v", res.Labels)
	}
	// A renamed genre keeps its books and still receives new ones.
	c.do("PATCH", "/genres/"+res.Labels[i].ID, `{"name":"Sci-fi"}`, 200, nil)
	c.do("PATCH", "/genres/"+res.Labels[i].ID, `{"name":"poetry"}`, 409, nil)
	var found struct{ Matches []struct{ Genres []string } }
	c.do("GET", "/books/search?title=the+left+hand+of+darkness", nil, 200, &found)
	if !slices.Equal(found.Matches[0].Genres, []string{"Sci-fi"}) {
		t.Errorf("suggested %q", found.Matches[0].Genres)
	}
	c.do("DELETE", "/genres/"+res.Labels[i].ID, nil, 204, nil)
	c.do("GET", "/entries/"+e.ID, nil, 200, &e)
	if len(e.Genres) != 0 {
		t.Errorf("the deleted genre is still there: %q", e.Genres)
	}
	c.do("GET", "/books/search?title=the+left+hand+of+darkness", nil, 200, &found)
	if len(found.Matches[0].Genres) != 0 {
		t.Errorf("a deleted genre was suggested: %q", found.Matches[0].Genres)
	}

	var tag library.Label
	c.do("POST", "/tags", `{"name":" Book  club "}`, 201, &tag)
	if tag.Name != "Book club" {
		t.Errorf("got %q", tag.Name)
	}
	c.do("POST", "/tags", `{"name":"book club"}`, 409, nil)
	c.do("POST", "/tags", `{"name":""}`, 422, nil)
	c.do("GET", "/tags", nil, 200, nil)
	c.do("PATCH", "/tags/"+tag.ID, `{"name":"Club"}`, 200, nil)
	c.do("DELETE", "/tags/"+tag.ID, nil, 204, nil)
	c.do("DELETE", "/tags/"+tag.ID, nil, 404, nil)
}

func TestImport(t *testing.T) {
	c, _ := start(t)
	c.add("Dune")
	var preview struct {
		Items   []struct{ Title, Author, Source, Link string }
		Ignored []string
	}
	c.do("POST", "/imports/preview", map[string]string{"filename": "list.csv", "content": "title,author,source,link\nPiranesi,Susanna Clarke,XYZ,https://xyz.example\n"}, 200, &preview)
	if len(preview.Items) != 1 || preview.Items[0].Source != "XYZ" || preview.Items[0].Link != "https://xyz.example" {
		t.Errorf("got %+v", preview)
	}
	c.do("POST", "/imports/preview", `{"filename":"a.csv","content":"nothing"}`, 422, nil)

	var res struct {
		Added   []library.Entry
		Skipped []string
	}
	c.do("POST", "/imports", `{"entries":[
		{"book":{"title":"Piranesi","authors":["Susanna Clarke"]},"recommendedBy":"XYZ","sourceLink":"https://xyz.example"},
		{"book":{"title":"Dune"}}, {"book":{"title":"Emma"},"recommendedBy":"XYZ"}, {"book":{"title":"emma"}}]}`, 200, &res)
	if len(res.Added) != 2 || res.Added[0].RecommendedBy != "XYZ" || res.Added[0].SourceLink != "https://xyz.example" || !slices.Equal(res.Skipped, []string{"Dune", "emma"}) {
		t.Errorf("got %+v", res)
	}
	c.wantRanking("Dune", "Piranesi", "Emma")

	// One invalid book means none are added.
	c.do("POST", "/imports", `{"entries":[{"book":{"title":"Ulysses"}},{"book":{"title":""}}]}`, 422, nil)
	c.wantRanking("Dune", "Piranesi", "Emma")
	c.do("POST", "/imports", `{"entries":[]}`, 422, nil)
	c.do("POST", "/imports/preview", map[string]string{"content": strings.Repeat("x", 3<<20)}, 413, nil)
}

func TestUsersAreSeparate(t *testing.T) {
	a, b := start(t)
	id := a.add("Dune").ID
	other := b.add("Dune").ID // the same facts share a row but not an entry

	if n := len(b.list("")); n != 1 {
		t.Errorf("Bob sees %d entries", n)
	}
	b.do("GET", "/entries/"+id, nil, 404, nil)
	b.do("PATCH", "/entries/"+id, `{"notes":"hi"}`, 404, nil)
	b.do("DELETE", "/entries/"+id, nil, 404, nil)
	b.do("POST", "/entries/"+id+"/move", `{"after":null}`, 404, nil)
	b.do("POST", "/entries/"+other+"/move", map[string]string{"after": id}, 422, nil)

	b.do("PATCH", "/entries/"+other, `{"book":{"title":"Dune, corrected","publisher":"Ace"}}`, 200, nil)
	if got := a.list("")[0].Book; got.Title != "Dune" || got.Publisher != "" {
		t.Errorf("Bob's edit changed Alice's book: %+v", got)
	}

	var tag library.Label
	a.do("POST", "/tags", `{"name":"Private"}`, 201, &tag)
	var tags struct{ Labels []library.Label }
	b.do("GET", "/tags", nil, 200, &tags)
	if len(tags.Labels) != 0 {
		t.Errorf("Bob sees Alice's tags: %+v", tags.Labels)
	}
	b.do("PATCH", "/tags/"+tag.ID, `{"name":"Mine"}`, 404, nil)
	b.do("DELETE", "/tags/"+tag.ID, nil, 404, nil)
}

func TestOtherWebsitesAreTurnedAway(t *testing.T) {
	c, _ := start(t)
	for name, change := range map[string]func(*http.Request){
		"another site":    func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
		"another origin":  func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
		"a form's format": func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
	} {
		req, _ := http.NewRequest("POST", c.base+"/api/v1/entries", strings.NewReader(`{"book":{"title":"x"}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-User", alice)
		change(req)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode < 400 {
			t.Errorf("%s: status %d", name, res.StatusCode)
		}
	}
	c.wantRanking()
}
