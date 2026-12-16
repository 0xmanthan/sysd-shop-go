-- 06: a shop with a public API that ten partners use. 1,000 products, 20,000 reviews.
TRUNCATE orders, reviews, products, users RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 1000) g;
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 100 FROM generate_series(1, 1000) g;
INSERT INTO reviews (product_id, user_id, rating, body)
  SELECT 1 + (g * 7919) % 1000, 1 + g % 1000, 1 + g % 5, 'Review ' || g FROM generate_series(1, 20000) g;
ANALYZE;
