-- 04: a flash sale. Products 1 to 3 are the sale items, 100 units each. Products 4 to 1000 are the normal
-- catalogue with plenty of stock. 5,000 users. No orders yet.
TRUNCATE orders, reviews, products, users RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 5000) g;
INSERT INTO products (name, price_cents, stock) VALUES
  ('Sale: limited sneakers', 4999, 100), ('Sale: limited jacket', 7999, 100), ('Sale: limited watch', 12999, 100);
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 1000000 FROM generate_series(4, 1000) g;
ANALYZE;
