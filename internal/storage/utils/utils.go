package utils

import (
	"log/slog"
	"simpleParser/internal/domain/models"
	"simpleParser/internal/domain/utils"
)

func ParsingToSlog(parsing models.Parsing) slog.Attr {
	result := slog.Group(
		"parsing",
		slog.Int64("id", parsing.Id),
		slog.String("status", utils.StatusToString(parsing.Status)),
		slog.String("url", parsing.URL.String()),
		slog.String("category", parsing.Category),
		slog.Time("start_date", parsing.StartDate),
		slog.Time("end_date", parsing.EndDate),
	)
	return result
}
