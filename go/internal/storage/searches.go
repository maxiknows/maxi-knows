package storage

import "database/sql"

func LogSearch(db *sql.DB, query string) error {
	_, err := db.Exec(`INSERT INTO search_log (query) VALUES ($1)`, query)
	return err
}
