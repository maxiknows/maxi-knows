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
	const maxAttempts = 10

	processed := 0
	importedCount := 0

	for _, term := range terms {
		if processed >= maxAttempts || importedCount >= maxTerms {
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

		time.Sleep(5 * time.Second)

		articleURL, err := findWikipediaArticle(term.Query, term.Language)
		if errors.Is(err, errNoArticle) {
			fmt.Println("No Wikipedia article found:", term.Query)
			continue
		}
		if err != nil {
			return err
		}

		article, err := scrapeArticle(articleURL, term.Language)
		if errors.Is(err, errNoArticle) {
			fmt.Println("No usable article content:", term.Query)
			continue
		}
		if err != nil {
			return err
		}

		title := strings.ToLower(article.Title)
		content := strings.ToLower(article.Content)

		if !strings.Contains(title, term.Query) &&
			!strings.Contains(content, term.Query) &&
			!strings.Contains(term.Query, title) {
			fmt.Println("No matching content:", term.Query)
			continue
		}

		imported, err := importArticle(article, databaseURL)
		if err != nil {
			return err
		}

		if imported {
			importedCount++
			fmt.Println("Imported:", article.Title)
		} else {
			fmt.Println("Already exists:", article.Title)
		}

		time.Sleep(5 * time.Second)
	}

	fmt.Println("Processed topics:", processed)
	fmt.Println("Imported articles:", importedCount)
	return nil
}
