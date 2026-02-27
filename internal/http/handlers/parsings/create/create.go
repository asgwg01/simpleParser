package create

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"simpleParser/internal/domain/utils"
	"simpleParser/internal/http/handlers"
	"simpleParser/internal/services/parser"
)

func NewHandler(log *slog.Logger, parser parser.IParserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const logPrefix = "handlers.parsings.create"
		log := log.With(
			slog.String("where", logPrefix),
		)
		log.Debug("Recive message", slog.String("method", r.Method), slog.String("url", r.URL.String()))

		requestDto := handlers.ParsingRequestDTO{}

		if err := json.NewDecoder(r.Body).Decode(&requestDto); err != nil {
			log.Error("Error Decode DTO", slog.String("err", err.Error()))

			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("error in request body: %s", err.Error()),
			}
			if err := json.NewEncoder(w).Encode(errDto); err != nil {
				log.Error("Error Encode DTO", slog.String("err", err.Error()))
				return
			}

			return
		}

		url, err := url.Parse(requestDto.URL)
		if err != nil {
			log.Error("Error Decode url", slog.String("err", err.Error()))

			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("error in request body: %s", err.Error()),
			}
			if err := json.NewEncoder(w).Encode(errDto); err != nil {
				log.Error("Error Encode DTO", slog.String("err", err.Error()))
				return
			}
		}

		parsing, err := parser.StartParsing(*url, requestDto.Category)
		if err != nil {
			log.Error("Start parsing error", slog.String("err", err.Error()))

			w.WriteHeader(http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("Start parsing error: %s", err.Error()),
			}
			if err := json.NewEncoder(w).Encode(errDto); err != nil {
				log.Error("Error Encode DTO", slog.String("err", err.Error()))
				return
			}
		}

		responceDto := handlers.ParsingResponceDTO{
			Id:            parsing.Id,
			ParsingStatus: utils.StatusToString(parsing.Status),
			StartAt:       parsing.StartDate,
			ParsingBaseDTO: handlers.ParsingBaseDTO{
				URL:      parsing.URL.String(),
				Category: parsing.Category,
			},
		}

		w.WriteHeader(http.StatusAccepted)
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(responceDto); err != nil {
			log.Error("Error Encode DTO")
			return
		}
	}
}
