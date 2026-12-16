-- 03: 10k products, but the traffic is on the top 100. Product 1 is the one on TV: 200,000 reviews.
-- Products 2 to 100 have 2,000 reviews each.
TRUNCATE orders, reviews, products, users, price_history, page_builds RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 1000) g;
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 100 FROM generate_series(1, 10000) g;
INSERT INTO reviews (product_id, user_id, rating, body)
  SELECT 1, 1 + g % 1000, (ARRAY[5,5,5,5,4,4,4,3,2,1])[1 + (g * 7) % 10], 'Review ' || g FROM generate_series(1, 200000) g;
INSERT INTO reviews (product_id, user_id, rating, body)
  SELECT 2 + g % 99, 1 + g % 1000, (ARRAY[5,5,5,4,4,4,3,3,2,1])[1 + (g * 13) % 10], 'Review ' || g FROM generate_series(1, 198000) g;
ANALYZE;
