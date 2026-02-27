package lentaparser

import (
	"log/slog"
	"net/http"
	"simpleParser/internal/domain/models"
)

type LentaParser struct {
	log *slog.Logger
}

func New(
	log *slog.Logger,
) *LentaParser {
	return &LentaParser{
		log: log,
	}
}

func (lp *LentaParser) Parse(client *http.Client, parsingId int64, category string) ([]models.Product, error) {
	const logPrefix = "parser.LentaParser.Parse"
	log := lp.log.With(
		slog.String("where", logPrefix),
		slog.Int64("parsingId", parsingId),
		slog.String("category", category),
	)

	log.Info("Start scan lenta")

	const ITEMS_URL = ""

	return []models.Product{}, nil
}
