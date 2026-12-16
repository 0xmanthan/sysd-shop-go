-- 02: a shop with history. 50k users, 10k products, 3 million orders over two years.
-- Drops every index on orders except the primary key, so the slow page starts slow.
DO $$ DECLARE r record; BEGIN
  FOR r IN SELECT indexname FROM pg_indexes WHERE tablename = 'orders' AND indexname <> 'orders_pkey' LOOP
    EXECUTE 'DROP INDEX IF EXISTS ' || quote_ident(r.indexname);
  END LOOP; END $$;
TRUNCATE orders, reviews, products, users RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 50000) g;
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 1000 FROM generate_series(1, 10000) g;
INSERT INTO orders (user_id, product_id, qty, total_cents, created_at)
  SELECT 1 + (g * 7919) % 50000, 1 + (g * 104729 + (g / 50000) * 3391) % 10000, 1 + g % 3, 500 + (g * 31) % 20000,
         now() - (g % 730) * interval '1 day' - (g % 86400) * interval '1 second'
  FROM generate_series(1::bigint, 3000000) g;
ANALYZE;
