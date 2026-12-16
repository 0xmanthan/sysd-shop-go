-- The shop's tables. Each incident's seed.sql fills them.
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
CREATE TABLE IF NOT EXISTS users    (id bigserial PRIMARY KEY, email text UNIQUE NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS products (id bigserial PRIMARY KEY, name text NOT NULL, price_cents int NOT NULL, stock int NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS reviews  (id bigserial PRIMARY KEY, product_id bigint NOT NULL REFERENCES products(id), user_id bigint NOT NULL REFERENCES users(id), rating int NOT NULL, body text, created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS reviews_product_id ON reviews (product_id);
CREATE TABLE IF NOT EXISTS orders   (id bigserial PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id), product_id bigint NOT NULL REFERENCES products(id), qty int NOT NULL, total_cents int NOT NULL, created_at timestamptz NOT NULL DEFAULT now());

-- 03: price changes, and a log of every product page the database builds (the grader reads it).
CREATE TABLE IF NOT EXISTS price_history (id bigserial PRIMARY KEY, product_id bigint NOT NULL, old_cents int NOT NULL, new_cents int NOT NULL, at timestamptz NOT NULL DEFAULT now());
CREATE UNLOGGED TABLE IF NOT EXISTS page_builds (product_id bigint NOT NULL, at timestamptz NOT NULL DEFAULT clock_timestamp());

-- 03: the full product page in one call: the product, its review count, average and star histogram.
-- Cheap for a product with a few reviews, expensive for one with 200,000.
CREATE OR REPLACE FUNCTION product_page(p bigint) RETURNS json LANGUAGE plpgsql AS $$
DECLARE page json;
BEGIN
  INSERT INTO page_builds (product_id) VALUES (p);
  SELECT json_build_object(
           'id', pr.id, 'name', pr.name, 'price_cents', pr.price_cents, 'stock', pr.stock,
           'reviews', (SELECT json_build_object(
                          'count', count(*),
                          'avg', coalesce(round(avg(rating), 1), 0),
                          'stars', json_build_array(count(*) FILTER (WHERE rating = 1), count(*) FILTER (WHERE rating = 2),
                                                    count(*) FILTER (WHERE rating = 3), count(*) FILTER (WHERE rating = 4),
                                                    count(*) FILTER (WHERE rating = 5)))
                       FROM reviews WHERE product_id = p))
    INTO page FROM products pr WHERE pr.id = p;
  RETURN page;
END $$;

-- 07: the buyer's own id for an order (sent again when the phone retries).
ALTER TABLE orders ADD COLUMN IF NOT EXISTS client_ref text;

-- 08 may turn orders into a partitioned table; every other incident starts from a plain one again.
DO $$ BEGIN
  IF (SELECT relkind FROM pg_class WHERE relname = 'orders' AND relnamespace = 'public'::regnamespace) = 'p' THEN
    DROP TABLE orders CASCADE;
    CREATE TABLE orders (id bigserial PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id), product_id bigint NOT NULL REFERENCES products(id),
                         qty int NOT NULL, total_cents int NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), client_ref text);
  END IF;
END $$;
DROP TABLE IF EXISTS orders_plain;
