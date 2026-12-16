-- 05: an empty shop that is about to get a lot of signups. sent_emails is the email provider's log.
CREATE TABLE IF NOT EXISTS sent_emails (id bigserial PRIMARY KEY, to_email text NOT NULL, subject text NOT NULL, idem_key text UNIQUE, at timestamptz NOT NULL DEFAULT clock_timestamp());
TRUNCATE orders, reviews, products, users, sent_emails RESTART IDENTITY;
INSERT INTO products (name, price_cents, stock) SELECT 'Product ' || g, 500 + (g * 37) % 20000, 100 FROM generate_series(1, 1000) g;
ANALYZE;
