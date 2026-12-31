package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

type SearchLog struct {
	Msg      string `json:"msg"`
	Query    string `json:"query"`
	Language string `json:"language"`
	Results  *int   `json:"results"`
}

type SearchTerm struct {
	Query    string
	Language string
	Count    int
}

func readSearchTerms(path string) ([]SearchTerm, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	counts := make(map[[2]string]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		var entry SearchLog

		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}

		if entry.Msg != "search" || entry.Results == nil || *entry.Results != 0 {
			continue
		}

		query := strings.ToLower(strings.TrimSpace(entry.Query))

		if query == "" || (entry.Language != "en" && entry.Language != "da") {
			continue
		}

		counts[[2]string{query, entry.Language}]++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	var terms []SearchTerm

	for key, count := range counts {
		terms = append(terms, SearchTerm{
			Query:    key[0],
			Language: key[1],
			Count:    count,
		})
	}

	sort.Slice(terms, func(i, j int) bool {
		return terms[i].Count > terms[j].Count
	})

	return terms, nil
}

func main() {
	logPath := flag.String("log", "", "Path to JSONL search log")
	topic := flag.String("topic", "", "Topic to search on Wikipedia")
	language := flag.String("language", "en", "Article language")
	importPage := flag.Bool("import", false, "Import article into database")
	maxTerms := flag.Int("max-terms", 3, "Maximum articles to import per batch (up to 10 attempts)")

	flag.Parse()

	if *topic != "" {
		articleURL, err := findWikipediaArticle(*topic, *language)
		if err != nil {
			log.Fatal(err)
		}

		article, err := scrapeArticle(articleURL, *language)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Title:", article.Title)
		fmt.Println("URL:", article.URL)
		fmt.Println("Language:", article.Language)
		fmt.Println("Content bytes:", len(article.Content))

		if *importPage {
			databaseURL := os.Getenv("IMPORT_DATABASE_URL")
			if databaseURL == "" {
				log.Fatal("IMPORT_DATABASE_URL is not set")
			}

			imported, err := importArticle(article, databaseURL)
			if err != nil {
				log.Fatal(err)
			}

			if imported {
				fmt.Println("Imported:", article.Title)
			} else {
				fmt.Println("Already exists:", article.Title)
			}
		}

		return
	}

	if *logPath == "" {
		log.Fatal("Missing -log or -topic argument")
	}

	terms, err := readSearchTerms(*logPath)
	if err != nil {
		log.Fatal(err)
	}

	if *importPage {
		if *maxTerms < 1 || *maxTerms > 10 {
			log.Fatal("max-terms must be between 1 and 10")
		}

		databaseURL := os.Getenv("IMPORT_DATABASE_URL")
		if databaseURL == "" {
			log.Fatal("IMPORT_DATABASE_URL is not set")
		}

		if err := processSearchTerms(terms, databaseURL, *maxTerms); err != nil {
			log.Fatal(err)
		}

		return
	}

	for _, term := range terms {
		fmt.Printf("%4d %s %q\n", term.Count, term.Language, term.Query)
	}
}
