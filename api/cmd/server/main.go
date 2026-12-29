// Command server runs the reading list API.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	api "github.com/cjrollo/reading-list/api"
	"github.com/cjrollo/reading-list/api/internal/catalog"
	"github.com/cjrollo/reading-list/api/internal/httpapi"
	"github.com/cjrollo/reading-list/api/internal/library"
	"github.com/cjrollo/reading-list/api/internal/store"
)

// localUser owns the lists until the app gets a sign-in.
const localUser = "00000000-0000-0000-0000-000000000001"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) > 1 && os.Args[1] == "health" {
		os.Exit(checkHealth())
	}
	if err := run(); err != nil {
		slog.Error("the API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL isn't set")
	}
	db, err := store.Open(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.EnsureUser(ctx, localUser, "Me", catalog.DefaultGenres()); err != nil {
		return fmt.Errorf("creating the local user: %w", err)
	}
	if err := db.CachePrune(ctx, catalog.MaxAge); err != nil {
		slog.Warn("couldn't tidy the lookup cache", "error", err)
	}

	books := catalog.New(db, sources()...)
	slog.Info("book sources", "in order", books.SourceNames())
	handler := (&httpapi.API{
		Library: library.NewService(db),
		Catalog: books,
		Genres:  db,
		User:    func(*http.Request) (string, error) { return localUser, nil },
		Ready:   db.Ping,
		OpenAPI: api.OpenAPI,
	}).Handler()

	server := &http.Server{
		Addr:              ":" + cmp.Or(os.Getenv("PORT"), "8080"),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	slog.Info("the API is ready", "address", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// sources lists the book sources in the order they are asked. Open Library is
// always on. The others need a key.
func sources() []catalog.Source {
	list := []catalog.Source{catalog.NewOpenLibrary(
		cmp.Or(os.Getenv("OPEN_LIBRARY_URL"), "https://openlibrary.org"), os.Getenv("OPEN_LIBRARY_CONTACT_EMAIL"))}
	if key := os.Getenv("GOOGLE_BOOKS_API_KEY"); key != "" {
		list = append(list, catalog.NewGoogleBooks("https://www.googleapis.com", key))
	}
	if key := os.Getenv("ISBNDB_API_KEY"); key != "" {
		list = append(list, catalog.NewISBNdb("https://api2.isbndb.com", key))
	}
	return list
}

// checkHealth lets Docker check the API from inside its container, which has no
// shell and no curl.
func checkHealth() int {
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Get("http://127.0.0.1:" + cmp.Or(os.Getenv("PORT"), "8080") + "/api/v1/health")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
