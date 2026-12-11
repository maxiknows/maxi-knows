// Command crawler crawls English Wikipedia and scrapes articles into the pages table.
//
//	go get github.com/gocolly/colly/v2 github.com/jackc/pgx/v5
//	DATABASE_URL=postgres://user:pass@localhost:5432/dbname go run ./cmd/crawler
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gocolly/colly/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	userAgent    = "MaxiKnowsCrawler/0.1 (school project; contact: toni0003@stud.ek.dk)"
	maxPages     = 100 // total requests per run
	maxDepth     = 2   // seed pages plus the pages they link to
	fallbackSeed = "https://en.wikipedia.org/wiki/Web_crawler"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Tables come from the project's SQL schema files, not from this program.
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	seeds := seedsFromSearches(db)
	if len(seeds) == 0 {
		seeds = []string{fallbackSeed}
	}
	crawl(db, seeds)
}

// seedsFromSearches picks start pages based on what people search for.
func seedsFromSearches(db *sql.DB) []string {
	rows, err := db.Query(`SELECT query FROM search_log
		GROUP BY query ORDER BY COUNT(*) DESC LIMIT 10`)
	if err != nil {
		log.Fatal(err)
	}
	var terms []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			log.Fatal(err)
		}
		terms = append(terms, t)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	rows.Close()

	var seeds []string
	for _, t := range terms {
		urls, err := searchWikipedia(t)
		if err != nil {
			log.Println("search failed:", t, err)
			continue
		}
		seeds = append(seeds, urls...)
		time.Sleep(time.Second)
	}
	return seeds
}

// searchWikipedia turns a search term into article URLs.
func searchWikipedia(term string) ([]string, error) {
	req, err := http.NewRequest(http.MethodGet,
		"https://en.wikipedia.org/w/api.php?action=opensearch&format=json&namespace=0&limit=3&search="+
			url.QueryEscape(term), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %s", res.Status)
	}

	// Response shape: [term, titles, descriptions, urls]
	var body []json.RawMessage
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, err
	}
	if len(body) < 4 {
		return nil, fmt.Errorf("unexpected response")
	}
	var urls []string
	err = json.Unmarshal(body[3], &urls)
	return urls, err
}

func crawl(db *sql.DB, seeds []string) {
	c := colly.NewCollector(
		colly.UserAgent(userAgent),
		colly.MaxDepth(maxDepth),
		colly.URLFilters(regexp.MustCompile(`^https://en\.wikipedia\.org/wiki/[^:?#]+$`)),
		colly.Async(true),
	)
	c.IgnoreRobotsTxt = false

	if err := c.Limit(&colly.LimitRule{DomainGlob: "*", Parallelism: 2, Delay: time.Second}); err != nil {
		log.Fatal(err)
	}

	var count atomic.Int32
	c.OnRequest(func(r *colly.Request) {
		if count.Add(1) > maxPages {
			r.Abort()
			return
		}
		log.Println("visiting", r.URL, "depth", r.Depth)
	})

	// Crawling: follow links found inside the article text.
	c.OnHTML("#mw-content-text p a[href]", func(e *colly.HTMLElement) {
		_ = e.Request.Visit(e.Attr("href"))
	})

	// Scraping: extract title and text from the HTML and store them.
	c.OnHTML("html", func(e *colly.HTMLElement) {
		title := strings.TrimSpace(e.ChildText("#firstHeading"))
		content := strings.TrimSpace(e.ChildText("#mw-content-text p"))
		if title == "" || content == "" {
			return
		}
		_, err := db.Exec(`INSERT INTO pages
			(title, url, language, last_updated, content)
			VALUES ($1, $2, 'en', CURRENT_TIMESTAMP, $3)
			ON CONFLICT (url) DO UPDATE SET
				title = EXCLUDED.title,
				content = EXCLUDED.content,
				last_updated = EXCLUDED.last_updated`,
			title, e.Request.URL.String(), content)
		if err != nil {
			log.Println("save failed:", title, err)
		}
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("error %s: %v", r.Request.URL, err)
	})

	for _, s := range seeds {
		if err := c.Visit(s); err != nil {
			log.Println("seed skipped:", s, err)
		}
	}
	c.Wait()
}
