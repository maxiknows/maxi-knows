package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

func processSearchTerms(
	terms []SearchTerm,
	databaseURL string,
	maxTerms int,
) error {
	processed := 0

	for _, term := range terms {
		if processed >= maxTerms {
			break
		}

		exists, err := hasSearchResults(
			term.Query, term.Language, databaseURL,
		)
		if err != nil {
			return err
		}

		if exists {
			fmt.Println("Already searchable:", term.Query)
			continue
		}

		processed++

		time.Sleep(2 * time.Second)

		articleURL, err := findWikipediaArticle(term.Query, term.Language)
		if errors.Is(err, errNoArticle) {
			fmt.Println("No Wikipedia article found")
			continue
		}
		if err != nil {
			return err
		}

		article, err := scrapeArticle(articleURL, term.Language)
		if errors.Is(err, errNoArticle) {
			fmt.Println("No usable article content")
			continue
		}
		if err != nil {
			return err
		}

		if !strings.Contains(
			strings.ToLower(article.Content), term.Query,
		) {
			fmt.Println("No matching content:", term.Query)
			continue
		}

		imported, err := importArticle(article, databaseURL)
		if err != nil {
			return err
		}

		if imported {
			fmt.Println("Imported:", article.Title)
		} else {
			fmt.Println("Already exists:", article.Title)
		}

		time.Sleep(2 * time.Second)
	}

	fmt.Println("Processed topics:", processed)
	return nil
}
