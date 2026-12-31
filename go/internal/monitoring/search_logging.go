package monitoring

import (
	"log/slog"
	"os"
	"strings"
	"unicode/utf8"
)

var searchLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// LogSearch logs search queries and their result counts.
func LogSearch(query, source, language string, results int) {
	query = strings.TrimSpace(query)

	if query == "" || utf8.RuneCountInString(query) > 200 {
		return
	}

	searchLogger.Info("search",
		"query", query,
		"source", source,
		"language", language,
		"results", results,
	)
}
