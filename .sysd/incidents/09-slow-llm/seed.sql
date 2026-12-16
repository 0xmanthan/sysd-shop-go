-- 09: 1,000 products, each with a short blurb written by a person (the fallback when the LLM is down).
ALTER TABLE products ADD COLUMN IF NOT EXISTS blurb text;
TRUNCATE orders, reviews, products, users RESTART IDENTITY;
INSERT INTO users (email) SELECT 'user' || g || '@example.com' FROM generate_series(1, 1000) g;
INSERT INTO products (name, price_cents, stock, blurb)
  SELECT 'Product ' || g, 500 + (g * 37) % 20000, 100, 'Product ' || g || ': a solid everyday pick.' FROM generate_series(1, 1000) g;
ANALYZE;
