// Package store keeps users, books, entries and labels in PostgreSQL.
package store

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/cjrollo/reading-list/api/internal/library"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store implements library.Store and the cache for book lookups.
type Store struct{ pool *pgxpool.Pool }

var _ library.Store = (*Store)(nil)

// Open connects to the database and brings its tables up to date.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("updating the database: %w", err)
	}
	return &Store{pool: pool}, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// EnsureUser creates a user with the starting genres, unless the ID is taken.
func (s *Store) EnsureUser(ctx context.Context, id, name string, genres []string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO users (id, name) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, name)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO labels (user_id, kind, name, canonical)
			SELECT $1, 'genre', g, g FROM unnest($2::text[]) g`, id, genres)
		return err
	})
}

const selectEntries = `
SELECT e.id, e.status, e.rank, e.recommended_by, e.source_link, to_char(e.date_read, 'YYYY-MM-DD'), e.rating, e.notes, e.added_at,
       b.title, b.subtitle, b.authors, b.publisher, b.first_published, b.edition_published,
       b.isbn13, b.isbn10, b.pages, b.cover_url, b.source, b.source_work_id, b.source_edition_id,
       ARRAY(SELECT l.name FROM entry_labels el JOIN labels l ON l.id = el.label_id
             WHERE el.entry_id = e.id AND l.kind = 'genre' ORDER BY lower(l.name)),
       ARRAY(SELECT l.name FROM entry_labels el JOIN labels l ON l.id = el.label_id
             WHERE el.entry_id = e.id AND l.kind = 'tag' ORDER BY lower(l.name))
FROM entries e JOIN books b ON b.id = e.book_id
WHERE e.user_id = $1`

func scanEntry(row pgx.CollectableRow) (library.Entry, error) {
	var e library.Entry
	b := &e.Book
	err := row.Scan(&e.ID, &e.Status, &e.Rank, &e.RecommendedBy, &e.SourceLink, &e.DateRead, &e.Rating, &e.Notes, &e.AddedAt,
		&b.Title, &b.Subtitle, &b.Authors, &b.Publisher, &b.FirstPublished, &b.EditionPublished,
		&b.ISBN13, &b.ISBN10, &b.Pages, &b.CoverURL, &b.Source, &b.SourceWorkID, &b.SourceEditionID,
		&e.Genres, &e.Tags)
	return e, err
}

// Entries lists To read by rank, Read by date read, and Reading by when the
// book was started.
func (s *Store) Entries(ctx context.Context, userID string, f library.Filter) ([]library.Entry, error) {
	rows, err := s.pool.Query(ctx, selectEntries+`
		AND ($2 = '' OR e.status = $2)
		AND ($3 = '' OR EXISTS (SELECT 1 FROM entry_labels el JOIN labels l ON l.id = el.label_id
			WHERE el.entry_id = e.id AND l.kind = 'genre' AND lower(l.name) = lower($3)))
		AND ($4 = '' OR EXISTS (SELECT 1 FROM entry_labels el JOIN labels l ON l.id = el.label_id
			WHERE el.entry_id = e.id AND l.kind = 'tag' AND lower(l.name) = lower($4)))
		ORDER BY e.status = 'read', e.status = 'to_read', e.rank, e.date_read DESC NULLS LAST, e.moved_at DESC, e.id`,
		userID, string(f.Status), f.Genre, f.Tag)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanEntry)
}

func (s *Store) Entry(ctx context.Context, userID, entryID string) (library.Entry, error) {
	return entry(ctx, s.pool, userID, entryID)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func entry(ctx context.Context, q querier, userID, entryID string) (library.Entry, error) {
	rows, err := q.Query(ctx, selectEntries+` AND e.id::text = $2`, userID, entryID)
	if err != nil {
		return library.Entry{}, err
	}
	e, err := pgx.CollectExactlyOneRow(rows, scanEntry)
	return e, translate(err)
}

// lockUser makes changes to one user's lists take turns, which keeps ranks
// consistent. Different users don't wait for each other.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	var one int
	return translate(tx.QueryRow(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&one))
}

func (s *Store) AddEntries(ctx context.Context, userID string, entries []library.NewEntry) ([]string, error) {
	var ids []string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		for _, n := range entries {
			bookID, err := saveBook(ctx, tx, n.Book)
			if err != nil {
				return err
			}
			var id string
			err = tx.QueryRow(ctx, `
				INSERT INTO entries (user_id, book_id, status, rank, recommended_by, date_read, rating, notes, source_link, added_at, moved_at)
				VALUES ($1, $2, $3,
					CASE WHEN $3 = 'to_read' THEN (SELECT coalesce(max(rank), 0) + 1 FROM entries WHERE user_id = $1) END,
					$4, $5::text::date, $6, $7, $8, clock_timestamp(), clock_timestamp())
				RETURNING id`,
				userID, bookID, string(n.Status), n.RecommendedBy, n.DateRead, n.Rating, n.Notes, n.SourceLink).Scan(&id)
			if err != nil {
				return err
			}
			if err := saveLabels(ctx, tx, userID, id, n.Genres, n.Tags); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	return ids, err
}

func (s *Store) UpdateEntry(ctx context.Context, userID, entryID string, change func(*library.Entry) (bool, error)) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		e, err := entry(ctx, tx, userID, entryID)
		if err != nil {
			return err
		}
		before := e.Status
		bookEdited, err := change(&e)
		if err != nil {
			return err
		}
		if bookEdited {
			bookID, err := saveBook(ctx, tx, e.Book)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE entries SET book_id = $2 WHERE id = $1`, e.ID, bookID); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `
			UPDATE entries SET recommended_by = $2, date_read = $3::text::date, rating = $4, notes = $5, status = $6, source_link = $8,
				rank = CASE WHEN $6 <> 'to_read' THEN NULL
				            WHEN status = 'to_read' THEN rank
				            ELSE (SELECT coalesce(max(rank), 0) + 1 FROM entries WHERE user_id = $7) END,
				moved_at = CASE WHEN status = $6 THEN moved_at ELSE now() END
			WHERE id = $1`,
			e.ID, e.RecommendedBy, e.DateRead, e.Rating, e.Notes, string(e.Status), userID, e.SourceLink)
		if err != nil {
			return err
		}
		if err := saveLabels(ctx, tx, userID, e.ID, e.Genres, e.Tags); err != nil {
			return err
		}
		if before == library.ToRead && e.Status != library.ToRead {
			return closeGaps(ctx, tx, userID)
		}
		return nil
	})
}

func (s *Store) DeleteEntry(ctx context.Context, userID, entryID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM entries WHERE user_id = $1 AND id::text = $2`, userID, entryID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return library.ErrNotFound
		}
		return closeGaps(ctx, tx, userID)
	})
}

func (s *Store) Rerank(ctx context.Context, userID string, order func([]string) ([]string, error)) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::text FROM entries WHERE user_id = $1 AND status = 'to_read' ORDER BY rank`, userID)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		ordered, err := order(ids)
		if err != nil || slices.Equal(ids, ordered) {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE entries e SET rank = o.rank
			FROM unnest($2::text[]) WITH ORDINALITY AS o (id, rank)
			WHERE e.user_id = $1 AND e.id = o.id::uuid`, userID, ordered)
		return err
	})
}

func closeGaps(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE entries e SET rank = o.rank
		FROM (SELECT id, row_number() OVER (ORDER BY rank) AS rank FROM entries
		      WHERE user_id = $1 AND status = 'to_read') o
		WHERE e.id = o.id AND e.rank <> o.rank`, userID)
	return err
}

func saveBook(ctx context.Context, tx pgx.Tx, b library.Book) (string, error) {
	facts, err := json.Marshal(b)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(facts)
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO books (fingerprint, title, subtitle, authors, publisher, first_published, edition_published,
			isbn13, isbn10, pages, cover_url, source, source_work_id, source_edition_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (fingerprint) DO UPDATE SET fingerprint = excluded.fingerprint
		RETURNING id`,
		sum[:], b.Title, b.Subtitle, b.Authors, b.Publisher, b.FirstPublished, b.EditionPublished,
		b.ISBN13, b.ISBN10, b.Pages, b.CoverURL, b.Source, b.SourceWorkID, b.SourceEditionID).Scan(&id)
	return id, err
}

// saveLabels replaces an entry's genres and tags, creating any that are new.
func saveLabels(ctx context.Context, tx pgx.Tx, userID, entryID string, genres, tags []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM entry_labels WHERE entry_id = $1`, entryID); err != nil {
		return err
	}
	for kind, names := range map[library.LabelKind][]string{library.Genre: genres, library.Tag: tags} {
		if len(names) == 0 {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO labels (user_id, kind, name) SELECT $1, $2, n FROM unnest($3::text[]) n
			ON CONFLICT (user_id, kind, lower(name)) DO NOTHING`, userID, string(kind), names)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO entry_labels (entry_id, label_id)
			SELECT $1, id FROM labels WHERE user_id = $2 AND kind = $3
				AND lower(name) IN (SELECT lower(n) FROM unnest($4::text[]) n)`, entryID, userID, string(kind), names)
		if err != nil {
			return err
		}
	}
	return nil
}

const labelColumns = `l.id::text, l.name, (SELECT count(*) FROM entry_labels el WHERE el.label_id = l.id)::int`

func (s *Store) Labels(ctx context.Context, userID string, kind library.LabelKind) ([]library.Label, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+labelColumns+` FROM labels l
		WHERE l.user_id = $1 AND l.kind = $2 ORDER BY lower(l.name)`, userID, string(kind))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[library.Label])
}

func (s *Store) AddLabel(ctx context.Context, userID string, kind library.LabelKind, name string) (library.Label, error) {
	return s.label(ctx, `INSERT INTO labels AS l (user_id, kind, name) VALUES ($1, $2, $3) RETURNING `+labelColumns,
		userID, string(kind), name)
}

func (s *Store) RenameLabel(ctx context.Context, userID string, kind library.LabelKind, id, name string) (library.Label, error) {
	return s.label(ctx, `UPDATE labels l SET name = $4 WHERE l.user_id = $1 AND l.kind = $2 AND l.id::text = $3
		RETURNING `+labelColumns, userID, string(kind), id, name)
}

func (s *Store) label(ctx context.Context, sql string, args ...any) (library.Label, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return library.Label{}, translate(err)
	}
	l, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[library.Label])
	return l, translate(err)
}

func (s *Store) DeleteLabel(ctx context.Context, userID string, kind library.LabelKind, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM labels WHERE user_id = $1 AND kind = $2 AND id::text = $3`, userID, string(kind), id)
	if err == nil && tag.RowsAffected() == 0 {
		return library.ErrNotFound
	}
	return err
}

// GenreNames maps each built-in genre the user has kept to its current name.
func (s *Store) GenreNames(ctx context.Context, userID string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT canonical, name FROM labels
		WHERE user_id = $1 AND kind = 'genre' AND canonical <> ''`, userID)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	var canonical, name string
	_, err = pgx.ForEachRow(rows, []any{&canonical, &name}, func() error {
		names[canonical] = name
		return nil
	})
	return names, err
}

// CacheGet returns a saved lookup that is newer than maxAge, if there is one.
func (s *Store) CacheGet(ctx context.Context, key string, maxAge time.Duration) ([]byte, bool) {
	var response []byte
	err := s.pool.QueryRow(ctx, `SELECT response FROM lookup_cache WHERE key = $1 AND fetched_at > $2`,
		key, time.Now().Add(-maxAge)).Scan(&response)
	return response, err == nil
}

func (s *Store) CachePut(ctx context.Context, key string, response []byte) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO lookup_cache (key, response) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET response = excluded.response, fetched_at = now()`, key, response)
	return err
}

// CachePrune deletes lookups older than maxAge.
func (s *Store) CachePrune(ctx context.Context, maxAge time.Duration) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM lookup_cache WHERE fetched_at < $1`, time.Now().Add(-maxAge))
	return err
}

func translate(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return library.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return library.ErrDuplicate
	}
	return err
}
