# Database Indexing

## Purpose

An indexing investigation was carried out to determine whether additional database indexes could improve the search functionality in Maxi Knows. The investigation was performed on SQLite before the migration to PostgreSQL. No experimental indexes were deployed.

## SQLite investigation (historical)

### Test environment

- A backup of the production SQLite database was created using SQLite's `.backup` command and checked with `PRAGMA integrity_check`.
- A separate local copy was used for the investigation in DataGrip. The production database was not modified.
- The existing schema, indexes and search query were examined using `EXPLAIN QUERY PLAN`.

The `pages` table in the test dataset contained 51 English pages and no Danish pages. SQLite had already created indexes for the primary key (`title`) and unique constraint (`url`):

| Index | Column |
| --- | --- |
| `sqlite_autoindex_pages_1` | `title` |
| `sqlite_autoindex_pages_2` | `url` |

### Search query

The SQLite search query used the following conditions:

```sql
WHERE language = ? AND content LIKE ?
```

The search term was surrounded by `%` wildcards to match text anywhere in the page content. An ordinary B-tree index on `content` cannot efficiently narrow down a search using a leading wildcard.

### Index experiment

Before adding an index, `EXPLAIN QUERY PLAN` returned:

```text
SCAN pages
```

An index on `language` was then created in the local test database:

```sql
CREATE INDEX IF NOT EXISTS idx_pages_language ON pages(language);
```

After adding the index, the query plan returned:

```text
SEARCH pages USING INDEX idx_pages_language (language=?)
```

SQLite used the new index, but all 51 pages had the same language. For an English search, the index therefore did not filter out any records. No execution-time benchmarks were performed, so no actual performance improvement was demonstrated.

### Result

The experimental index was not committed or deployed. With the small dataset and its language distribution, an additional language index was unlikely to provide a meaningful improvement for English searches. Indexes also require storage and maintenance when data is written.

The investigation showed that an index appearing in a query plan is not, on its own, evidence of improved performance. Indexing decisions should be based on the actual queries, data distribution and performance measurements.

## Current PostgreSQL implementation

The application now uses PostgreSQL 18. Both the page search and the search API use parameterized SQL with the following conditions:

```sql
WHERE language = $1 AND content ILIKE $2 ESCAPE ''
```

The Go application passes the search term surrounded by `%` wildcards. `ILIKE` provides case-insensitive pattern matching, and `ESCAPE ''` disables the escape character.

The version-controlled PostgreSQL schema defines a primary key and a unique constraint on `pages.title` and `pages.url`, respectively. PostgreSQL automatically creates indexes for these constraints. The schema does not define additional indexes for `pages.language` or `pages.content`.

The SQLite query plans above are historical results. They do not establish which query plan PostgreSQL uses or how fast the current search is. No PostgreSQL indexing benchmark is documented, and indexes added manually to the production database cannot be verified from the repository alone.

## Potential improvements

If the dataset grows, further investigations could include:

- Using `EXPLAIN (ANALYZE, BUFFERS)` on a separate PostgreSQL test database to compare query plans and execution times with representative search terms and data.
- Evaluating a language index if the dataset contains a sufficiently selective distribution of languages.
- Evaluating PostgreSQL's `pg_trgm` extension and a suitable GIN or GiST index for substring searches.
- Evaluating PostgreSQL full-text search for word-based searches. This would change search semantics and is not a direct replacement for arbitrary substring matching.
- Measuring the storage and write overhead of any additional indexes before deciding whether to deploy them.

These are possible future improvements, not implemented or tested features. SQLite FTS5 was considered during the original investigation, but it is specific to SQLite and is no longer relevant to the current database implementation.

## Related documentation and source files

- [PostgreSQL migration](postgresql-migration.md)
- [PostgreSQL schema](../go/migrations/001_initial_schema.sql)
- [Search query](../go/internal/storage/queries.go)
- [Search API](../go/internal/handlers/api.go)
