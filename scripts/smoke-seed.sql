-- One row, so the search test goes through a real result instead of an empty list.
INSERT INTO pages (title, url, language, content)
VALUES ('Smoke Test Page', 'https://example.com/smoke', 'en', 'A page that exists so the test search has a hit.');