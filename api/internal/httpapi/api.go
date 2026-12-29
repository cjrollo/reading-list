// Package httpapi is the reading list's web API. It turns requests into calls
// on the library, the catalog and the importer, and their answers into JSON.
// openapi.yaml, next to go.mod, is its contract.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/cjrollo/reading-list/api/internal/catalog"
	"github.com/cjrollo/reading-list/api/internal/importer"
	"github.com/cjrollo/reading-list/api/internal/library"
)

const maxBody = 2 << 20

// UserFunc says whose lists a request is for. Today every request belongs to
// the one local user. When the app gets a sign-in, only this changes.
type UserFunc func(*http.Request) (userID string, err error)

// Genres gives the current name of each built-in genre a user has kept.
type Genres interface {
	GenreNames(ctx context.Context, userID string) (map[string]string, error)
}

type API struct {
	Library *library.Service
	Catalog *catalog.Catalog
	Genres  Genres
	User    UserFunc
	Ready   func(context.Context) error
	OpenAPI []byte
}

// Handler routes every request under /api/v1.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", a.health)
	mux.HandleFunc("GET /api/v1/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(a.OpenAPI)
	})
	mux.HandleFunc("GET /api/v1/sources", a.user(a.sources))
	mux.HandleFunc("GET /api/v1/books/search", a.user(a.searchBooks))
	mux.HandleFunc("GET /api/v1/books/editions", a.user(a.editions))

	mux.HandleFunc("GET /api/v1/entries", a.user(a.listEntries))
	mux.HandleFunc("POST /api/v1/entries", a.user(a.addEntry))
	mux.HandleFunc("GET /api/v1/entries/{id}", a.user(a.getEntry))
	mux.HandleFunc("PATCH /api/v1/entries/{id}", a.user(a.updateEntry))
	mux.HandleFunc("DELETE /api/v1/entries/{id}", a.user(a.deleteEntry))
	mux.HandleFunc("POST /api/v1/entries/{id}/move", a.user(a.moveEntry))

	for path, kind := range map[string]library.LabelKind{"genres": library.Genre, "tags": library.Tag} {
		mux.HandleFunc("GET /api/v1/"+path, a.user(a.listLabels(kind)))
		mux.HandleFunc("POST /api/v1/"+path, a.user(a.addLabel(kind)))
		mux.HandleFunc("PATCH /api/v1/"+path+"/{id}", a.user(a.renameLabel(kind)))
		mux.HandleFunc("DELETE /api/v1/"+path+"/{id}", a.user(a.deleteLabel(kind)))
	}

	mux.HandleFunc("POST /api/v1/imports/preview", a.user(a.previewImport))
	mux.HandleFunc("POST /api/v1/imports", a.user(a.runImport))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "There is nothing at this address.")
	})

	// Without a sign-in, another website open in the same browser could try to
	// change the lists. This turns such requests away.
	return logRequests(http.NewCrossOriginProtection().Handler(mux))
}

type userHandler func(w http.ResponseWriter, r *http.Request, userID string) error

func (a *API) user(h userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := a.User(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Please sign in.")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		if err := h(w, r, userID); err != nil {
			respondError(w, r, err)
		}
	}
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.Ready(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", "The database isn't answering.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) sources(w http.ResponseWriter, _ *http.Request, _ string) error {
	writeJSON(w, http.StatusOK, map[string]any{"sources": a.Catalog.SourceNames()})
	return nil
}

type onList struct {
	ID     string         `json:"id"`
	Status library.Status `json:"status"`
}

type foundBook struct {
	Book         library.Book `json:"book"`
	Genres       []string     `json:"genres"`
	EditionCount int          `json:"editionCount"`
	OnList       *onList      `json:"onList"`
}

func (a *API) searchBooks(w http.ResponseWriter, r *http.Request, userID string) error {
	q := catalog.Query{Title: strings.TrimSpace(r.URL.Query().Get("title")), Author: strings.TrimSpace(r.URL.Query().Get("author"))}
	if q.Title == "" || len(q.Title) > 300 || len(q.Author) > 300 {
		return &library.InvalidError{Message: "Enter a title or an ISBN of at most 300 characters."}
	}
	matches, err := a.Catalog.Search(r.Context(), q)
	if err != nil {
		return err
	}
	entries, err := a.Library.Entries(r.Context(), userID, library.Filter{})
	if err != nil {
		return err
	}
	names, err := a.Genres.GenreNames(r.Context(), userID)
	if err != nil {
		return err
	}
	known := library.NewMatcher(entries)
	out := make([]foundBook, 0, len(matches))
	for _, m := range matches {
		m.Book.Authors = library.CleanNames(m.Book.Authors)
		f := foundBook{Book: m.Book, EditionCount: m.EditionCount, Genres: []string{}}
		for _, g := range catalog.GenresFor(m.Subjects) {
			if name, kept := names[g]; kept {
				f.Genres = append(f.Genres, name)
			}
		}
		if e := known.Find(m.Book); e != nil {
			f.OnList = &onList{ID: e.ID, Status: e.Status}
		}
		out = append(out, f)
	}
	writeJSON(w, http.StatusOK, map[string]any{"matches": out})
	return nil
}

func (a *API) editions(w http.ResponseWriter, r *http.Request, _ string) error {
	editions, err := a.Catalog.Editions(r.Context(), r.URL.Query().Get("source"), r.URL.Query().Get("workId"))
	if err != nil {
		return err
	}
	if editions == nil {
		editions = []catalog.Edition{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"editions": editions})
	return nil
}

func (a *API) listEntries(w http.ResponseWriter, r *http.Request, userID string) error {
	q := r.URL.Query()
	entries, err := a.Library.Entries(r.Context(), userID,
		library.Filter{Status: library.Status(q.Get("status")), Genre: q.Get("genre"), Tag: q.Get("tag")})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": orEmpty(entries)})
	return nil
}

func (a *API) getEntry(w http.ResponseWriter, r *http.Request, userID string) error {
	e, err := a.Library.Entry(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, e)
	return nil
}

func (a *API) addEntry(w http.ResponseWriter, r *http.Request, userID string) error {
	var n library.NewEntry
	if err := readJSON(r, &n); err != nil {
		return err
	}
	e, err := a.Library.Add(r.Context(), userID, n)
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/api/v1/entries/"+e.ID)
	writeJSON(w, http.StatusCreated, e)
	return nil
}

func (a *API) updateEntry(w http.ResponseWriter, r *http.Request, userID string) error {
	var c library.EntryChange
	if err := readJSON(r, &c); err != nil {
		return err
	}
	e, err := a.Library.Update(r.Context(), userID, r.PathValue("id"), c)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, e)
	return nil
}

func (a *API) deleteEntry(w http.ResponseWriter, r *http.Request, userID string) error {
	if err := a.Library.Delete(r.Context(), userID, r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (a *API) moveEntry(w http.ResponseWriter, r *http.Request, userID string) error {
	var body struct {
		After library.Optional[string] `json:"after"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	if !body.After.Set {
		return &library.InvalidError{Message: `Say which book to place this one after, or null for the top.`}
	}
	if err := a.Library.Move(r.Context(), userID, r.PathValue("id"), body.After.Value); err != nil {
		return err
	}
	return a.listEntries(w, withQuery(r, "status=to_read"), userID)
}

func withQuery(r *http.Request, query string) *http.Request {
	r = r.Clone(r.Context())
	r.URL.RawQuery = query
	return r
}

type labelName struct {
	Name string `json:"name"`
}

func (a *API) listLabels(kind library.LabelKind) userHandler {
	return func(w http.ResponseWriter, r *http.Request, userID string) error {
		labels, err := a.Library.Labels(r.Context(), userID, kind)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, map[string]any{"labels": orEmpty(labels)})
		return nil
	}
}

func (a *API) addLabel(kind library.LabelKind) userHandler {
	return func(w http.ResponseWriter, r *http.Request, userID string) error {
		var body labelName
		if err := readJSON(r, &body); err != nil {
			return err
		}
		l, err := a.Library.AddLabel(r.Context(), userID, kind, body.Name)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusCreated, l)
		return nil
	}
}

func (a *API) renameLabel(kind library.LabelKind) userHandler {
	return func(w http.ResponseWriter, r *http.Request, userID string) error {
		var body labelName
		if err := readJSON(r, &body); err != nil {
			return err
		}
		l, err := a.Library.RenameLabel(r.Context(), userID, kind, r.PathValue("id"), body.Name)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, l)
		return nil
	}
}

func (a *API) deleteLabel(kind library.LabelKind) userHandler {
	return func(w http.ResponseWriter, r *http.Request, userID string) error {
		if err := a.Library.DeleteLabel(r.Context(), userID, kind, r.PathValue("id")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func (a *API) previewImport(w http.ResponseWriter, r *http.Request, _ string) error {
	var body struct {
		Filename string `json:"filename"`
		Content  string `json:"content"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	res, err := importer.Parse(body.Filename, body.Content)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, res)
	return nil
}

func (a *API) runImport(w http.ResponseWriter, r *http.Request, userID string) error {
	var body struct {
		Entries []library.NewEntry `json:"entries"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	if len(body.Entries) == 0 || len(body.Entries) > importer.MaxItems {
		return &library.InvalidError{Message: "An import must hold from 1 to 200 books."}
	}
	added, skipped, err := a.Library.AddMany(r.Context(), userID, body.Entries)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"added": orEmpty(added), "skipped": orEmpty(skipped)})
	return nil
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

func readJSON(r *http.Request, into any) error {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		return &library.InvalidError{Message: "Send the request as application/json."}
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return err
		}
		return &library.InvalidError{Message: "The request isn't valid: " + strings.TrimPrefix(err.Error(), "json: ")}
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return &library.InvalidError{Message: "The request has something after its JSON."}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func respondError(w http.ResponseWriter, r *http.Request, err error) {
	var inv *library.InvalidError
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &inv):
		writeError(w, http.StatusUnprocessableEntity, "invalid", inv.Message)
	case errors.As(err, &tooBig):
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "That is too big. The limit is 2 MB.")
	case errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "That isn't here any more.")
	case errors.Is(err, library.ErrDuplicate):
		writeError(w, http.StatusConflict, "duplicate", "That is already here.")
	case errors.Is(err, catalog.ErrUnavailable):
		writeError(w, http.StatusBadGateway, "sources_unavailable", "The book sources can't be reached right now.")
	case r.Context().Err() != nil: // the browser went away; nobody is listening
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "Something went wrong. The details are in the API's log.")
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, rec := time.Now(), &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path != "/api/v1/health" {
			slog.InfoContext(r.Context(), "request", "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "ms", time.Since(start).Milliseconds())
		}
	})
}
