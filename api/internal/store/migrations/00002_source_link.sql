-- +goose Up
ALTER TABLE entries ADD COLUMN source_link text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE entries DROP COLUMN source_link;
