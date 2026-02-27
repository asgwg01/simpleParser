package list

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"simpleParser/internal/http/handlers"
	"simpleParser/internal/http/handlers/utils"
	sParser "simpleParser/internal/services/parser"
)

func NewHandler(log *slog.Logger, parser sParser.IParserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const logPrefix = "handlers.products.list"
		log := log.With(
			slog.String("where", logPrefix),
		)
		log.Debug("Recive message", slog.String("method", r.Method), slog.String("url", r.URL.String()))

		filter, err := handlers.ParseQueryFilter(r.URL)
		if err != nil {
			if errors.Is(err, handlers.ErrorQueryParsingIdIsEmpty) {
				w.WriteHeader(http.StatusBadRequest)
				w.Header().Set("Content-Type", "application/json")

				errDto := handlers.ErrorDTO{
					Error: "empty query parametr parsing_id, is required",
				}
				if err := json.NewEncoder(w).Encode(errDto); err != nil {
					log.Error("Error Encode DTO", slog.String("err", err.Error()))
					return
				}
			} else {
				log.Error("failed to parse data", slog.String("err", err.Error()))

				w.WriteHeader(http.StatusBadRequest)
				w.Header().Set("Content-Type", "application/json")

				errDto := handlers.ErrorDTO{
					Error: fmt.Sprintf("failed to parse data %s", err.Error()),
				}
				if err := json.NewEncoder(w).Encode(errDto); err != nil {
					log.Error("Error Encode DTO", slog.String("err", err.Error()))
					return
				}
			}
			return
		}

		log.Debug("Recive filters",
			slog.String("filter", fmt.Sprintf("%#v", filter)),
		)

		products, err := parser.GetParsingResults(filter)
		if err != nil {
			log.Error("Get parsing results error", slog.String("err", err.Error()))

			if errors.Is(err, sParser.ErrorParsingNotFound) {
				w.WriteHeader(http.StatusNotFound)
				w.Header().Set("Content-Type", "application/json")

				errDto := handlers.ErrorDTO{
					Error: fmt.Sprintf("parsing with id %d is not found", filter.ParsingId),
				}
				if err := json.NewEncoder(w).Encode(errDto); err != nil {
					log.Error("Error Encode DTO", slog.String("err", err.Error()))
					return
				}

				return
			} else if errors.Is(err, sParser.ErrorParsingIsRunning) {
				w.WriteHeader(http.StatusNotFound)
				w.Header().Set("Content-Type", "application/json")

				errDto := handlers.ErrorDTO{
					Error: fmt.Sprintf("parsing with id %d is still runing", filter.ParsingId),
				}
				if err := json.NewEncoder(w).Encode(errDto); err != nil {
					log.Error("Error Encode DTO", slog.String("err", err.Error()))
					return
				}

				return
			}

			w.WriteHeader(http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("Get parsing results error: %s", err.Error()),
			}
			if err := json.NewEncoder(w).Encode(errDto); err != nil {
				log.Error("Error Encode DTO", slog.String("err", err.Error()))
				return
			}

			return
		}

		responceDto := utils.ProductModelsToDTOs(products)

		log.Debug("products list write", slog.String("list", fmt.Sprintf("%v", responceDto)))

		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(responceDto); err != nil {
			log.Error("Error Encode DTO")
			return
		}
	}
}
