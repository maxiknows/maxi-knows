package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"maxi-knows/internal/monitoring"
	"maxi-knows/internal/storage"
)

func SearchAPIHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		language := r.URL.Query().Get("language")

		if !r.URL.Query().Has("q") {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
				"statusCode": 422,
				"message":    "q is required",
			})
			return
		}

		if language == "" {
			language = "en"
		}

		monitoring.SearchRequests.WithLabelValues("api").Inc()

		rows, err := db.Query(
			"SELECT url, title, content FROM pages WHERE language = $1 AND content ILIKE $2 ESCAPE ''",
			language, "%"+q+"%",
		)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		defer rows.Close()

		results := []SearchResult{}

		for rows.Next() {
			var result SearchResult
			if err := rows.Scan(
				&result.URL,
				&result.Title,
				&result.Description,
			); err != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}
			results = append(results, result)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		if len(results) == 0 {
			monitoring.SearchZeroResults.WithLabelValues("api").Inc()
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"data": results,
		})

		if q != "" {
			if err := storage.LogSearch(db, q); err != nil {
				log.Println("search log:", err) // don't fail the search over this
			}
		}

	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
