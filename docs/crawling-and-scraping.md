# Web Crawling and Scraping

## Motivation

Monitoring revealed that a large proportion of search requests returned zero results.

To address this problem, Maxi Knows implements an automated crawler and scraper that enriches the searchable content based on previously unsuccessful searches.

The implementation establishes a feedback loop between monitoring, structured logging and continuous improvement.

## Implementation

The crawler is implemented in Go as a separate executable using the Colly web scraping library and Wikipedia's MediaWiki Search API.

| File | Responsibility |
| --- | --- |
| `go/cmd/crawler/main.go` | CLI arguments, log parsing and prioritisation of search terms |
| `go/cmd/crawler/wikipedia.go` | Wikipedia API requests and HTML scraping |
| `go/cmd/crawler/database.go` | PostgreSQL queries and article insertion |
| `go/cmd/crawler/batch.go` | Batch processing and import limits |
| `scripts/run-crawler.sh` | Execution and log collection |

## Workflow

1. Collect structured application logs from Docker.
2. Identify searches that returned zero results.
3. Normalise and group search terms by query and language.
4. Sort search terms by frequency in descending order.
5. Check whether the database already contains matching content using the application's shared search logic.
6. Find an article candidate using the MediaWiki Search API.
7. Extract the article title and text using Colly.
8. Check whether the search term occurs in the title or content, or whether the article title occurs in the search term.
9. Insert the article into PostgreSQL if the relevance check passes.

### Log processing

The crawler reads JSON Lines (JSONL) and selects search events where the number of results is zero.

Search terms are trimmed and converted to lowercase.
Only English (`en`) and Danish (`da`) search terms are processed.

Malformed JSON entries and unsupported languages are ignored.

### Crawling

Wikipedia's MediaWiki Search API is used to discover article candidates based on unsuccessful search terms.

The crawler requests one article candidate per topic and restricts searches to the main article namespace.

The API supports full-text search rather than relying on OpenSearch suggestions.

This is targeted article discovery rather than recursive crawling of hyperlinks across multiple websites.

### Scraping

Colly retrieves the selected Wikipedia article and extracts information using CSS selectors:

| Selector | Extracted information |
| --- | --- |
| `#firstHeading` | Article title |
| `#mw-content-text p` | Article paragraph text |

The extracted information is represented as an article containing a title, URL, language and textual content.

## Database integration

Articles are stored in the existing PostgreSQL `pages` table.

The insertion includes:

- `title`
- `url`
- `language`
- `last_updated`
- `content`

Parameterized SQL queries are used for database operations.

The crawler checks whether a search term already has matching content before attempting to import additional content.

The insertion uses `ON CONFLICT DO NOTHING` to avoid inserting duplicate records when a database constraint is violated.

Imported content includes source attribution, the original Wikipedia URL and a CC BY-SA 4.0 licence notice.

## Search improvements

The web search, API search and crawler use the same search function in `go/internal/storage/queries.go`.

The search is performed in two stages:

1. Case-insensitive substring matching using PostgreSQL
   `ILIKE` against article titles and content.
2. PostgreSQL full-text search as a fallback when the
   initial search returns no results.

The fallback uses English text normalisation, stemming and weighted ranking, giving article titles greater importance than article content.

Documents matching all search terms are prioritised.
Partial matches against article titles are also accepted.

The shared search function reduces duplication and ensures that the crawler uses the same matching logic as the application.

No additional database tables, indexes or external search services are required by this implementation.

## Docker integration

The multi-stage Dockerfile builds two Go executables:

- `maxi-knows`
- `crawler`

Both executables are included in the same Docker image.

The production Docker Compose configuration defines the crawler as a separate service under the `crawler` profile.

The crawler uses the same application image but executes a different command.

```yaml
command:
  ["./crawler", "-log", "/dev/stdin", "-max-terms", "3", "-import"]
```

The service is configured with the following resource limits:

| Resource | Limit |
| --- | --- |
| Memory | 256 MB (`256m`) |
| CPU | 0.5 CPU |
| Restart policy | `no` |

The crawler runs as a short-lived container and is not started as part of the normal long-running application stack.

## Database credentials

The crawler receives its PostgreSQL connection string through the `IMPORT_DATABASE_URL` environment variable.

Docker Compose obtains this value from `CRAWLER_DATABASE_URL`, allowing the crawler to use database credentials separate from the main application.

The production credentials are managed outside version control in `.env.production`.

Database access should follow the principle of least privilege, restricting the crawler to the permissions required to read and insert searchable content.

## Automation

The crawler is executed automatically on the Azure VM using a cron job.

The following entry was verified on 31 December 2026:

```cron
17,47 * * * * umask 077; /usr/bin/bash /home/azureuser/maxi-knows/scripts/run-crawler.sh >> /home/azureuser/crawler.log 2>&1
```

The crawler runs twice per hour, at minute 17 and minute 47, according to the VM's configured cron timezone.

The execution script:

- Uses `set -euo pipefail` for shell error handling.
- Uses `umask 077` to restrict access to newly created files.
- Uses `flock` to prevent overlapping script executions.
- Collects application logs from the previous 24 hours,
  limited to the last 10,000 log lines.
- Pipes the logs into the crawler container through stdin.
- Removes the temporary crawler container after execution.
- Stores the requested retry timestamp in
  `.crawler-retry-after` on the host.
- Skips scheduled crawler executions while a cooldown
  is active.

The cron job appends standard output and standard error to `/home/azureuser/crawler.log`.

## Safety and resource management

Several restrictions reduce the crawler's impact on external services and the production infrastructure.

| Mechanism | Purpose |
| --- | --- |
| Allowed domains | Restricts scraping to the selected Wikipedia domain |
| Robots.txt | Colly is configured to respect robots.txt |
| User-Agent | Identifies the crawler as MaxiKnowsStudyBot |
| Maximum depth of 1 | Prevents recursive crawling |
| Maximum requests of 1 per collector | Limits article fetching |
| Parallelism of 1 | Prevents concurrent scraping by the collector |
| Request delays | Uses five-second delays to reduce request frequency |
| Maxlag | Requests that Wikipedia reject API requests during excessive replication lag |
| Retry-After | Stops the batch on handled overload or rate-limit errors and postpones subsequent executions |
| HTTP timeouts | Prevents individual requests from waiting indefinitely |
| Batch limit | Imports a maximum of 3 articles per scheduled execution |
| Attempt limit | Processes up to 10 article discovery attempts per batch |
| Duplicate prevention | Avoids inserting conflicting database records |
| File locking | Prevents overlapping scheduled script executions |
| Docker resource limits | Restricts CPU and memory consumption |

The crawler handles Retry-After values expressed as seconds or HTTP dates. If no valid value is provided for a handled overload or rate-limit response, a default cooldown of one hour is used.

The cooldown is persisted on the host so that it survives the removal of the temporary crawler container.

## Manual verification

The crawler executable and its available CLI arguments can be inspected on the production VM:

```bash
docker exec maxi-knows-maxi-knows-1 ./crawler -h
```

The scheduled execution log can be inspected with:

```bash
tail -n 50 /home/azureuser/crawler.log
```

To inspect the configured cron job:

```bash
crontab -l
```

On 31 December 2026, the deployed application returned HTTP 200 and the crawler executable was verified inside the deployed application container.

## Limitations

- Imported content depends on Wikipedia availability.
- Scraping depends on Wikipedia's HTML structure.
- Only English and Danish article discovery is supported.
- Search terms may contain personal or sensitive information,
  which must be considered when sending queries to an external
  service.
- The same search logs may be examined across multiple
  executions because the collection window covers 24 hours.
- Existing articles are not automatically updated.
- The crawler does not remove existing database records.
- The crawler's operational logs are not integrated into a
  centralised logging platform.
- Automated log retention and rotation have not been verified.
- The effect on search quality and zero-result rates requires
  subsequent monitoring and evaluation.
- The full-text search fallback currently uses English
  text normalisation.
- Partial title matches and the crawler's text-based
  relevance check do not guarantee relevant results.
- Full-text search is evaluated without a dedicated
  full-text index, which may affect performance as
  the dataset grows.

## Related documentation

- [Logging](logging.md)
- [Monitoring](monitoring.md)
- [System architecture](system-architecture.md)
- [CI/CD](ci-cd.md)
- [PostgreSQL migration](postgresql-migration.md)