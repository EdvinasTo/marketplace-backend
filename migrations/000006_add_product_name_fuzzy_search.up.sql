CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS products_name_trgm_idx
    ON products USING gin (lower(name) gin_trgm_ops);
