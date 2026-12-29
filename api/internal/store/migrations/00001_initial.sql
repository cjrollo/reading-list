-- +goose Up
CREATE TABLE users (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A row holds the facts of one edition and never changes. Editing a book points
-- the entry at another row, so one user's edit can't alter another user's book.
-- Users who hold identical facts share the row.
CREATE TABLE books (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    fingerprint       bytea NOT NULL UNIQUE,
    title             text NOT NULL,
    subtitle          text NOT NULL,
    authors           text[] NOT NULL,
    publisher         text NOT NULL,
    first_published   text NOT NULL,
    edition_published text NOT NULL,
    isbn13            text NOT NULL,
    isbn10            text NOT NULL,
    pages             integer,
    cover_url         text NOT NULL,
    source            text NOT NULL,
    source_work_id    text NOT NULL,
    source_edition_id text NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE entries (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    book_id        uuid NOT NULL REFERENCES books,
    status         text NOT NULL CHECK (status IN ('to_read', 'reading', 'read')),
    -- Position on the To read list, counting from 1. Other lists aren't ranked.
    rank           integer CHECK (rank > 0),
    recommended_by text NOT NULL DEFAULT '',
    date_read      date,
    rating         smallint CHECK (rating BETWEEN 1 AND 5),
    notes          text NOT NULL DEFAULT '',
    added_at       timestamptz NOT NULL DEFAULT now(),
    moved_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'to_read') = (rank IS NOT NULL)),
    CHECK (date_read IS NULL OR status = 'read'),
    -- Checked at commit, because reordering passes through repeated ranks.
    CONSTRAINT entries_rank_unique UNIQUE (user_id, rank) DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX entries_user_status ON entries (user_id, status);

CREATE TABLE labels (
    id        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id   uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    kind      text NOT NULL CHECK (kind IN ('genre', 'tag')),
    name      text NOT NULL,
    -- The built-in genre this started as. It survives renaming, so that new
    -- books keep landing in a genre the user has renamed.
    canonical text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX labels_name ON labels (user_id, kind, lower(name));

CREATE TABLE entry_labels (
    entry_id uuid NOT NULL REFERENCES entries ON DELETE CASCADE,
    label_id uuid NOT NULL REFERENCES labels ON DELETE CASCADE,
    PRIMARY KEY (entry_id, label_id)
);
CREATE INDEX entry_labels_label ON entry_labels (label_id);

CREATE TABLE lookup_cache (
    key        text PRIMARY KEY,
    response   jsonb NOT NULL,
    fetched_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE lookup_cache, entry_labels, labels, entries, books, users;
