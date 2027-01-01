package storage

import (
	"context"
	"database/sql"
	"log"
	"time"
)

type Page struct {
	Title    string
	URL      string
	Language string
	Content  string
}

// InsertUserQuery inserts a hardcoded test user into the database.
// This is currently only used for testing the database connection and queries.
// It should later be replaced with a function that accepts real user input.
func InsertUserQuery(db *sql.DB) (int64, error) {
	query := `
		INSERT INTO users (username, email, password)
		VALUES ('johndoe', 'john@example.com', '5f4dcc3b5aa765d61d8327deb882cf99')
		RETURNING id
	`

	var lastID int64

	err := db.QueryRow(query).Scan(&lastID)
	if err != nil {
		return 0, err
	}

	return lastID, nil
}

func GetUserIDQuery(db *sql.DB) (int, error) {
	query := "SELECT id FROM users WHERE username = 'johndoe'"

	var id int

	err := db.QueryRow(query).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func GetUserByIDQuery(db *sql.DB) (int, string, string, string, error) {
	query := "SELECT id, username, email, password FROM users WHERE id = 1"

	row := db.QueryRow(query)

	var id int
	var username, email, password string

	err := row.Scan(&id, &username, &email, &password)
	if err != nil {
		return 0, "", "", "", err
	}

	return id, username, email, password, nil
}

func GetUserByUsernameQuery(db *sql.DB) (int, string, string, string, error) {
	query := `
		SELECT id, username, email, password
		FROM users
		WHERE username = 'johndoe'
	`

	row := db.QueryRow(query)

	var id int
	var username, email, password string

	err := row.Scan(&id, &username, &email, &password)
	if err != nil {
		return 0, "", "", "", err
	}

	return id, username, email, password, nil
}

func SearchPagesQuery(db *sql.DB, searchTerm string, language string) ([]Page, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
		SELECT title, url, language, content
		FROM pages
		WHERE language = $1
		AND (
			title ILIKE $2 ESCAPE ''
			OR content ILIKE $2 ESCAPE ''
		)
	`

	rows, err := db.QueryContext(ctx, query, language, "%"+searchTerm+"%")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []Page

	for rows.Next() {
		var page Page

		err := rows.Scan(
			&page.Title,
			&page.URL,
			&page.Language,
			&page.Content,
		)

		if err != nil {
			log.Printf("SearchPagesQuery row scan error: %v", err)
			continue
		}

		pages = append(pages, page)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Use full-text search only when substring search finds no results.
	if len(pages) == 0 {
		return searchPagesFallback(ctx, db, searchTerm, language)
	}

	return pages, nil
}

func searchPagesFallback(ctx context.Context, db *sql.DB, searchTerm string, language string) ([]Page, error) {
	query := `
        WITH documents AS (
            SELECT title, url, language, content,
                setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
                setweight(to_tsvector('english', coalesce(content, '')), 'D') AS document
            FROM pages
            WHERE language = $1
        ),
        search AS (
            SELECT plainto_tsquery('english', $2) AS terms
        )
        SELECT title, url, language, content
        FROM documents, search
        WHERE document @@ terms
            OR to_tsvector('english', coalesce(title, ''))
                @@ (replace(terms::text, ' & ', ' | ')::tsquery)
        ORDER BY
            (document @@ terms) DESC,
            ts_rank(
                document,
                replace(terms::text, ' & ', ' | ')::tsquery
            ) DESC,
            title ASC
    `

	rows, err := db.QueryContext(ctx, query, language, searchTerm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []Page

	for rows.Next() {
		var page Page

		if err := rows.Scan(
			&page.Title,
			&page.URL,
			&page.Language,
			&page.Content,
		); err != nil {
			return nil, err
		}

		pages = append(pages, page)
	}

	return pages, rows.Err()
}
