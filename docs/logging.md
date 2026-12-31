# Logging

Maxi Knows uses structured search logging to understand user search behaviour and identify gaps in the searchable content.

## Structured logging

Search logging is implemented using Go's standard library
`log/slog` with a `JSONHandler`.

The implementation is located in
[search_logging.go](../go/internal/monitoring/search_logging.go).

Each log entry contains the following fields:

| Field | Description |
| --- | --- |
| `time` | Timestamp of the log entry |
| `level` | Log severity level |
| `msg` | Event name (`search`) |
| `query` | Search term |
| `source` | Search source (`web` or `api`) |
| `language` | Search language |
| `results` | Number of search results |

Example log entry:

```json
{
  "time": "2026-12-31T12:00:00Z",
  "level": "INFO",
  "msg": "search",
  "query": "golang",
  "source": "web",
  "language": "en",
  "results": 0
}
```

In practice, each JSON object is written on a single line, using the JSON Lines (JSONL) format.

## Integration

Search logging is integrated into both search handlers:

- [Web search handler](../go/internal/handlers/pages.go)
- [API search handler](../go/internal/handlers/api.go)

Search events are logged after successful database queries, regardless of whether the search returns any results.

Empty or whitespace-only queries and queries exceeding 200 Unicode characters are excluded from search logging.

## Docker logging

Search events are written to standard output (`stdout`), allowing Docker to collect the application logs.

The logs can be inspected on the production VM:

```bash
docker logs --tail 100 maxi-knows-maxi-knows-1
```

To follow logs in real time:

```bash
docker logs -f maxi-knows-maxi-knows-1
```

No separate application log file or logging service is required for the search logging implementation.

## Monitoring and feedback loop

Prometheus metrics provide aggregated information about search requests and searches returning zero results.
Structured logs provide additional context by identifying the individual search terms associated with those results.
The crawler uses these logs to identify frequently searched terms that return no results and attempts to enrich the searchable content with relevant Wikipedia articles.
This establishes a feedback loop between monitoring, user behaviour and continuous improvement.

## Security and limitations

- Search log entries do not explicitly include usernames,
  session tokens, passwords or IP addresses.
- Search terms may still contain personal or sensitive
  information entered by users.
- Search logs should therefore not be publicly exposed
  or committed to version control.
- The query-length restriction limits individual query
  size but does not anonymise the logged content.
- Search logging does not replace general application
  error logging or infrastructure monitoring.
- Log retention and rotation require separate configuration
  and verification.

## Related documentation

- [Monitoring](monitoring.md)
- [Crawling and scraping](crawling-and-scraping.md)
- [System architecture](system-architecture.md)