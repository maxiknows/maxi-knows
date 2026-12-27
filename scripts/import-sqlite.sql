COPY users (id, username, email, password, must_change_password)
FROM '/tmp/users.csv'
WITH (FORMAT CSV, HEADER MATCH, FORCE_NOT_NULL (username, email, password));

COPY pages (title, url, language, last_updated, content)
FROM '/tmp/pages.csv'
WITH (FORMAT CSV, HEADER MATCH, FORCE_NOT_NULL (title, url, language, content), FORCE_NULL (last_updated));

COPY sessions (token_hash, user_id, expires_at)
FROM '/tmp/sessions.csv'
WITH (FORMAT CSV, HEADER MATCH, FORCE_NOT_NULL (token_hash));

ALTER TABLE users ALTER COLUMN id RESTART WITH :next_user_id;