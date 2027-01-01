package handlers

import (
	"database/sql"
	"encoding/json"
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

		pages, err := storage.SearchPagesQuery(db, q, language)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		results := []SearchResult{}

		for _, page := range pages {
			results = append(results, SearchResult{
				URL:         page.URL,
				Title:       page.Title,
				Description: page.Content,
			})
		}

		if len(results) == 0 {
			monitoring.SearchZeroResults.WithLabelValues("api").Inc()
		}

		monitoring.LogSearch(q, "api", language, len(results))

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"data": results,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
