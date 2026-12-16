-- 08: two years of a busy shop: 10 million orders, 2025-01-01 to 2026-12-31, one every ~6.3 s.
-- With an index on (created_at, id), which the list already uses. Takes a minute or two.
TRUNCATE orders, reviews, products, users RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 50000) g;
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 1000 FROM generate_series(1, 10000) g;
DROP INDEX IF EXISTS orders_created_at_id;
SET session_replication_role = replica;  -- skip the foreign-key checks while loading (the ids are valid)
INSERT INTO orders (user_id, product_id, qty, total_cents, created_at)
  SELECT 1 + (g * 7919) % 50000, 1 + (g * 104729) % 10000, 1, 500 + (g * 37) % 20000,
         timestamptz '2025-01-01 00:00:00+00' + g * interval '6.3 seconds'
  FROM generate_series(1::bigint, 10000000) g;
SET session_replication_role = origin;
CREATE INDEX orders_created_at_id ON orders (created_at, id);
VACUUM ANALYZE orders;
