package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

const userAgent = "MaxiKnowsStudyBot/1.0 (https://github.com/maxiknows/maxi-knows)"

var errNoArticle = errors.New("no usable Wikipedia article found")

type Article struct {
	Title    string
	URL      string
	Language string
	Content  string
}

// findWikipediaArticle uses MediaWiki's Search API.
func findWikipediaArticle(query, language string) (string, error) {
	if language != "en" && language != "da" {
		return "", fmt.Errorf("unsupported language")
	}

	params := url.Values{
		"action":      {"query"},
		"list":        {"search"},
		"format":      {"json"},
		"srnamespace": {"0"},
		"srlimit":     {"1"},
		"srsearch":    {query},
		"srprop":      {""},
		"maxlag":      {"5"},
	}

	endpoint := "https://" + language +
		".wikipedia.org/w/api.php?" + params.Encode()

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: 10 * time.Second}

	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusTooManyRequests ||
		res.StatusCode == http.StatusServiceUnavailable {
		reportRetryAfter(res.Header.Get("Retry-After"))
	}

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"unexpected HTTP status from Wikipedia: %d",
			res.StatusCode,
		)
	}

	var result struct {
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`

		Error *struct {
			Code string `json:"code"`
			Info string `json:"info"`
		} `json:"error"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Error != nil {
		if result.Error.Code == "maxlag" ||
			result.Error.Code == "ratelimited" ||
			result.Error.Code == "cirrussearch-too-busy-error" {
			reportRetryAfter(res.Header.Get("Retry-After"))
		}

		return "", fmt.Errorf(
			"Wikipedia API error: %s",
			result.Error.Code,
		)
	}

	if len(result.Query.Search) == 0 {
		return "", errNoArticle
	}

	title := strings.ReplaceAll(result.Query.Search[0].Title, " ", "_")

	return fmt.Sprintf(
		"https://%s.wikipedia.org/wiki/%s",
		language,
		url.PathEscape(title),
	), nil
}

// scrapeArticle extracts text from one Wikipedia article.
func scrapeArticle(articleURL, language string) (Article, error) {
	var article Article

	c := colly.NewCollector(
		colly.UserAgent(userAgent),
		colly.AllowedDomains(language+".wikipedia.org"),
		colly.MaxDepth(1),
		colly.MaxRequests(1),
	)

	c.IgnoreRobotsTxt = false
	c.SetRequestTimeout(15 * time.Second)

	if err := c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 1,
		Delay:       5 * time.Second,
	}); err != nil {
		return article, err
	}

	c.OnError(func(r *colly.Response, err error) {
		if r != nil && r.Headers != nil {
			if r.StatusCode == http.StatusTooManyRequests ||
				r.StatusCode == http.StatusServiceUnavailable {
				reportRetryAfter(r.Headers.Get("Retry-After"))
			}
		}
	})

	c.OnHTML("html", func(e *colly.HTMLElement) {
		article = Article{
			Title:    strings.TrimSpace(e.ChildText("#firstHeading")),
			URL:      e.Request.URL.String(),
			Language: language,
			Content:  strings.TrimSpace(e.ChildText("#mw-content-text p")),
		}
	})

	time.Sleep(5 * time.Second)

	if err := c.Visit(articleURL); err != nil {
		return article, err
	}

	if article.Title == "" || article.Content == "" {
		return article, errNoArticle
	}

	return article, nil
}

// reportRetryAfter reports when Wikipedia allows requests again.
func reportRetryAfter(value string) {
	value = strings.TrimSpace(value)

	// Default cooldown when no valid Retry-After is provided.
	retryAt := time.Now().Add(time.Hour)

	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		retryAt = time.Now().Add(time.Duration(seconds) * time.Second)
	} else if parsed, err := http.ParseTime(value); err == nil {
		retryAt = parsed
	}

	fmt.Printf("RETRY_AFTER_UNTIL=%d\n", retryAt.Unix())
}
