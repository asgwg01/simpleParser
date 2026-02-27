package list

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"simpleParser/internal/http/handlers"
	"simpleParser/internal/http/handlers/utils"
	sParser "simpleParser/internal/services/parser"
)

func NewHandler(log *slog.Logger, parser sParser.IParserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const logPrefix = "handlers.parsings.list"
		log := log.With(
			slog.String("where", logPrefix),
		)
		log.Debug("Recive message", slog.String("method", r.Method), slog.String("url", r.URL.String()))

		parsings, err := parser.GetParsingInfos()
		if err != nil {
			log.Error("Get parsing infos error", slog.String("err", err.Error()))

			w.WriteHeader(http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("Get parsing results error: %s", err.Error()),
			}
			if err := json.NewEncoder(w).Encode(errDto); err != nil {
				log.Error("Error Encode DTO", slog.String("err", err.Error()))
				return
			}
		}

		responceDto := utils.ParsingModelsToDTOs(parsings)

		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(responceDto); err != nil {
			log.Error("Error Encode DTO")
			return
		}
	}
}
