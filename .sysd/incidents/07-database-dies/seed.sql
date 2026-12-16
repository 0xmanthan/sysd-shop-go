-- 07: a normal shop taking orders. 1,000 users, 1,000 products with plenty of stock.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS client_ref text;
DROP INDEX IF EXISTS orders_client_ref;
TRUNCATE orders, reviews, products, users RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 1000) g;
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 1000000 FROM generate_series(1, 1000) g;
ANALYZE;
