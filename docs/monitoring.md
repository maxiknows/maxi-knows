# Monitoring

Maxi Knows uses Prometheus to collect application metrics and Grafana to visualize them. Both run as separate Docker Compose services on the same Azure VM as the Go application, PostgreSQL and Nginx.

## Prometheus

The Go application exposes metrics through `GET /metrics` on port 8080 using the Prometheus Go client. The [Prometheus configuration](../prometheus.yml) defines two scrape jobs:

| Job | Target | Scrape interval |
| --- | --- | --- |
| `maxiknows-app` | `maxi-knows:8080` | 5 seconds |
| `prometheus` | `prometheus:9090` | 5 seconds |

The global scrape and evaluation intervals are 15 seconds, but both configured scrape jobs override the scrape interval to 5 seconds. Both jobs use the default `/metrics` path. Prometheus stores time-series data in the persistent `prometheus_data` Docker volume. It does not publish a port to the VM host. Nginx returns HTTP 403 for the public `/metrics` path, while Prometheus accesses the application directly through the Compose network.

## Application metrics

The custom metrics are defined in [metrics.go](../go/internal/monitoring/metrics.go).

| Metric | Type | Description |
| --- | --- | --- |
| `maxiknows_registered_users` | Gauge | Total number of registered users in PostgreSQL |
| `maxiknows_users_with_valid_sessions` | Gauge | Number of distinct users with at least one non-expired session |
| `maxiknows_search_requests_total` | Counter | Search requests, separated by `source` (`web` or `api`) |
| `maxiknows_search_zero_results_total` | Counter | Searches returning no results, separated by `source` |
| `maxiknows_http_responses_total` | Counter | Completed requests handled by the application middleware, excluding `/metrics` |
| `maxiknows_request_duration_seconds` | Histogram | Application request duration in seconds, excluding `/metrics` |

The Prometheus client also exposes standard Go runtime and process metrics, including CPU time.

### Metric collection

- The [monitoring middleware](../go/internal/monitoring/middleware.go) increments the HTTP response counter and records elapsed request time after the handler returns. It excludes requests to `/metrics` so scrapes do not inflate these traffic metrics.
- The [web search handler](../go/internal/handlers/pages.go) records searches with a non-empty query. The [API search handler](../go/internal/handlers/api.go) records searches after checking that the `q` parameter is present. Both increment the zero-results counter after a successful search returns no matches.
- Each metrics scrape queries PostgreSQL for the registered-user count and the distinct-user count for valid sessions. If these queries fail, the application logs the error and returns HTTP 503 to the scraper.

A valid session is not the same as a user actively browsing the site. Sessions may remain valid for up to 24 hours. Counters are held in application memory and reset when the application restarts; Prometheus can retain earlier samples in its volume.

## Structured logging and automated content enrichment

Prometheus metrics provide aggregated information about search requests and searches returning zero results.
Structured search logging complements these metrics by recording individual search terms, their source, language and number of results.
Based on these logs, an automated crawler identifies frequently unsuccessful search terms and attempts to enrich the searchable content with relevant Wikipedia articles.
The crawler runs every 30 minutes on the Azure VM through a scheduled cron job.
This establishes a feedback loop between monitoring, user behaviour and continuous improvement.
The effectiveness of the solution can be evaluated through subsequent monitoring of zero-result search rates.

See [Logging](logging.md) and [Crawling and scraping](crawling-and-scraping.md) for implementation details.

## Grafana

Grafana is configured to be served through Nginx at `https://maxi-knows.dk/grafana/`. Its data is stored in the `grafana_data` volume. The administrator password is supplied through an environment variable, not stored in the dashboard or Compose file.

The repository contains an exported [Grafana dashboard](../grafana/dashboard.json) with seven panels:

| Panel | What it shows |
| --- | --- |
| Registered users | Total registered users |
| Users with valid sessions | Users with at least one non-expired session |
| Search requests | Cumulative search counters by source |
| Searches with zero results | Cumulative zero-result counters by source |
| HTTP responses | Cumulative application response counter |
| Average HTTP request duration | Mean request duration calculated from histogram rates over five minutes |
| Application CPU usage | Process CPU consumption calculated over five minutes |

The average duration panel uses:

```promql
rate(maxiknows_request_duration_seconds_sum[5m])
/
rate(maxiknows_request_duration_seconds_count[5m])
```

The CPU panel uses `100 * rate(process_cpu_seconds_total{job="maxiknows-app"}[5m])`. This measures CPU consumption relative to one logical CPU, not the percentage of total VM CPU capacity.

### Dashboard setup

The [deployment workflow](../.github/workflows/deployment.yml) copies both `prometheus.yml` and `grafana/dashboard.json` to the VM. However, the production Compose configuration does not mount dashboard provisioning files into Grafana. Copying the JSON file does not automatically import or update a dashboard.

If configuring a fresh Grafana instance, add a Prometheus data source with the internal URL `http://prometheus:9090`, import `grafana/dashboard.json`, and select that data source for `DS_PROMETHEUS`. The configured dashboard and data-source settings are not independently verified on the VM.

## External monitoring and deployment checks

Earlier project logs describe a Postman monitor for `GET /api/search?q=JavaScript`. It ran hourly and checked for HTTP 200 and a non-empty response body. A separate collection was created because the monitor setup required tests for all endpoints in the selected collection. The hourly interval was chosen within the documented free request allowance at the time. This check measured the availability of one endpoint, not the relevance or number of search results. Its current target, schedule and operational status have not been verified following infrastructure changes. It should not be treated as evidence of current uptime.

The deployment workflow also runs a smoke test against the HTTPS website after deployment. This verifies selected application functionality at deployment time, but is not continuous uptime monitoring.

## Historical monitoring observations

The following observations were recorded in Mandatory II during the operational period. They describe earlier measurements and experiences, not current values or a verification of the final PostgreSQL deployment. The exact measurement dates are omitted.

### Availability and infrastructure costs

The first Azure VM became unavailable when its credits ran out. Postman detected the outage and sent an email notification. Its availability checks subsequently showed recovery, but detecting the outage did not prevent it.

When setting up the replacement VM, the group configured Azure budget alerts at 25%, 50%, 75% and 100% of the defined budget. Monthly infrastructure costs and average daily expenses were also collected as part of the KPI assignment. The project separately experienced insufficient VM RAM.

This highlighted the difference between reactive and proactive monitoring. Availability checks reveal that a service has become unavailable, whereas budget alerts can provide warning of a financial risk before it causes downtime. Infrastructure costs and resource capacity are therefore relevant to availability as well as application behaviour. The continued status of the budget alerts after shutdown has not been verified.

### Application performance and user behaviour

Monitoring was expanded from external availability checks to application metrics and user telemetry using Prometheus and Grafana. Mandatory II recorded the following observations during an earlier monitoring period:

| Indicator | Historical observation |
| --- | --- |
| Registered users | 5,690 |
| Users with valid sessions | 327 |
| Cumulative HTTP responses | More than 50,000 |
| Searches returning zero results | A large proportion of observed searches |
| Average HTTP request duration | Remained low during the observed period |
| Application CPU usage | Remained low during the observed period |

These figures are historical dashboard observations, not the final database row counts or lifetime request totals. The number of users with valid sessions does not indicate how many users were actively browsing at that moment. Cumulative application counters can reset when the application restarts. No exact zero-result percentage, latency percentile or CPU average is asserted here.

Search requests through the website and API were deliberately distinguished because automated requests, including Postman monitoring, can influence search statistics. The observations suggested that a technically responsive application does not necessarily provide useful search results. The group identified the need to investigate why many searches returned no matches and considered web crawling as a way to improve search results. The monitoring data alone does not establish the cause of the zero-result searches or demonstrate the effect of any later improvement.

### Lessons and proposed improvements

The group identified several ways to improve monitoring and use metrics as a continuous feedback mechanism:

- Display daily HTTP responses and daily user registrations rather than relying solely on cumulative values.
- Display the proportion of searches returning zero results, separated by source where appropriate, to help identify patterns over time.
- Monitor CPU, RAM and disk usage at the VM level, rather than relying only on application process metrics. Azure infrastructure CPU and CPU-credit measurements were already considered separately from the Grafana application dashboard.
- Include Azure costs and remaining credits in the Grafana dashboard to complement the existing Azure budget alerts.
- Collect and evaluate more data before drawing conclusions about user behaviour or the effectiveness of application changes.

These were proposed improvements in Mandatory II. The final exported dashboard still contains the seven panels described above; the proposed additional panels and host-level monitoring are not established by the repository. See [Choices and challenges](choices-and-challenges.md) for the broader decision history.

## Limitations

- The monitoring services share the application VM. A VM outage can interrupt both the website and its monitoring.
- No Prometheus alerting rules or Alertmanager service are defined in the repository. Grafana alert settings, if configured outside the repository, have not been verified.
- The response counter and duration histogram are not labelled by route or HTTP status code. They cannot directly establish search-specific latency or an HTTP error rate.
- The exported dashboard shows average request duration, not search-specific 95th-percentile latency. The existing [SLA](sla.md) search-latency target cannot be verified from that panel alone.
- The CPU metric measures the application process, not all containers or the VM. No dedicated PostgreSQL or host exporter is configured in the Compose file.
- The repository contains dashboard definitions, not historical measurement results. The historical observations above are based on Mandatory II; additional claims about traffic patterns, uptime or performance require collected metrics or screenshots.

This document describes the monitoring configuration.
Service availability and current metric values depend
on the operational status of the Azure VM.

## Related documentation

- [Production Docker Compose configuration](../compose.yaml)
- [Prometheus configuration](../prometheus.yml)
- [Grafana dashboard](../grafana/dashboard.json)
- [Nginx configuration](../nginx/nginx.conf)
- [CI/CD](ci-cd.md)
- [HTTPS and domain](https-and-domain.md)
- [Logging](logging.md)
- [Crawling and scraping](crawling-and-scraping.md)
