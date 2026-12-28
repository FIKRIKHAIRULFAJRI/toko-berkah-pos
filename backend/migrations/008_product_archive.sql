BEGIN;
-- Products that already have stock or sales history are hidden instead of
-- physically deleted so that historical references stay intact.
ALTER TABLE pos.products ADD COLUMN archived_at timestamptz;
CREATE INDEX products_visible_name_idx ON pos.products (lower(name), id) WHERE archived_at IS NULL;
COMMIT;
