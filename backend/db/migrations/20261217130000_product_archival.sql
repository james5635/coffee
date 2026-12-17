-- +goose Up
ALTER TABLE products
  ADD COLUMN IF NOT EXISTS is_archived BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX IF NOT EXISTS products_is_archived_idx ON products(is_archived);

-- +goose Down
ALTER TABLE products
  DROP COLUMN IF EXISTS is_archived;
DROP INDEX IF EXISTS products_is_archived_idx;
