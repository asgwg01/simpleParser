package get

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"simpleParser/internal/domain/models"
	"simpleParser/internal/domain/utils"
	"simpleParser/internal/http/handlers"
	sParser "simpleParser/internal/services/parser"
	"strconv"

	"github.com/gorilla/mux"
)

func NewHandler(log *slog.Logger, parser sParser.IParserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const logPrefix = "handlers.parsings.get"
		log := log.With(
			slog.String("where", logPrefix),
		)
		log.Debug("Recive message", slog.String("method", r.Method), slog.String("url", r.URL.String()))

		vars := mux.Vars(r)
		idStr := vars["id"]

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			log.Error("failed parse int")

			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("failed parse int %s: %s", idStr, err.Error()),
			}
			if err := json.NewEncoder(w).Encode(errDto); err != nil {
				log.Error("Error Encode DTO", slog.String("err", err.Error()))
				return
			}

			return
		}

		parsing, err := parser.GetParsingInfo(id)
		if err != nil {
			log.Error("Get parsing error", slog.String("err", err.Error()))

			if errors.Is(err, sParser.ErrorParsingNotFound) {
				w.WriteHeader(http.StatusNotFound)
				w.Header().Set("Content-Type", "application/json")

				errDto := handlers.ErrorDTO{
					Error: fmt.Sprintf("parsing with id %d in tot found", id),
				}
				if err := json.NewEncoder(w).Encode(errDto); err != nil {
					log.Error("Error Encode DTO", slog.String("err", err.Error()))
					return
				}
			}

			w.WriteHeader(http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")

			errDto := handlers.ErrorDTO{
				Error: fmt.Sprintf("Get parsing info error: %s", err.Error()),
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
		if parsing.Status == models.StatusFinished {
			time := parsing.EndDate
			responceDto.EndAt = &time
		}

		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(responceDto); err != nil {
			log.Error("Error Encode DTO")
			return
		}
	}
}
