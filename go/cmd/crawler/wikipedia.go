package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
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

// findWikipediaArticle uses Wikipedia's OpenSearch API.
func findWikipediaArticle(query, language string) (string, error) {
	if language != "en" && language != "da" {
		return "", fmt.Errorf("unsupported language")
	}

	params := url.Values{
		"action":    {"opensearch"},
		"format":    {"json"},
		"namespace": {"0"},
		"limit":     {"1"},
		"search":    {query},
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

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected HTTP status from Wikipedia: %d", res.StatusCode)	
	}

	var result []json.RawMessage

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result) < 4 {
		return "", fmt.Errorf("unexpected Wikipedia response")
	}

	var urls []string

	if err := json.Unmarshal(result[3], &urls); err != nil {
		return "", err
	}

	if len(urls) == 0 {
		return "", errNoArticle
	}

	return urls[0], nil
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
		Delay:       2 * time.Second,
	}); err != nil {
		return article, err
	}

	c.OnHTML("html", func(e *colly.HTMLElement) {
		article = Article{
			Title:    strings.TrimSpace(e.ChildText("#firstHeading")),
			URL:      e.Request.URL.String(),
			Language: language,
			Content:  strings.TrimSpace(e.ChildText("#mw-content-text p")),
		}
	})

	time.Sleep(2 * time.Second)

	if err := c.Visit(articleURL); err != nil {
		return article, err
	}

	if article.Title == "" || article.Content == "" {
		return article, errNoArticle
	}

	return article, nil
}
