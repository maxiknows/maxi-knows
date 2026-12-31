package monitoring

import (
	"log/slog"
	"os"
	"strings"
	"unicode/utf8"
)

var searchLogger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// LogZeroResultSearch logs searches that return no results
func LogZeroResultSearch(query, source, language string) {
	query = strings.TrimSpace(query)

	if query == "" || utf8.RuneCountInString(query) > 200 {
		return
	}

	searchLogger.Info("search",
		"query", query,
		"source", source,
		"language", language,
		"results", 0,
	)
}
