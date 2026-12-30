package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func importArticle(article Article, databaseURL string) (bool, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return false, err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	attribution := fmt.Sprintf(
		"Source: Wikipedia contributors - %s. %s. "+
			"License: CC BY-SA 4.0 "+
			"(https://creativecommons.org/licenses/by-sa/4.0/). "+
			"Article text extracted; formatting removed.",
		article.Title,
		article.URL,
	)

	content := attribution + "\n\n" + article.Content

	result, err := db.ExecContext(ctx, `
		INSERT INTO pages
			(title, url, language, last_updated, content)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP, $4)
		ON CONFLICT DO NOTHING
	`,
		article.Title,
		article.URL,
		article.Language,
		content,
	)

	if err != nil {
		return false, err
	}

	count, err := result.RowsAffected()
	return count > 0, err
}

func hasSearchResults(query, language, databaseURL string) (bool, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return false, err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var exists bool

	err = db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pages
			WHERE language = $1
			  AND content ILIKE $2 ESCAPE ''
		)
	`, language, "%"+query+"%").Scan(&exists)

	return exists, err
}
