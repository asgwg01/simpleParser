package utils

import (
	"simpleParser/internal/domain/models"
	"simpleParser/internal/domain/utils"
	"simpleParser/internal/http/handlers"
)

func ProductModelsToDTOs(models []models.Product) []handlers.ProductsDTO {
	result := make([]handlers.ProductsDTO, 0, len(models))

	for _, model := range models {
		result = append(result, handlers.ProductsDTO{
			Id:        model.Id,
			ParsingId: model.ParsingId,
			Name:      model.Name,
			Price:     model.Price,
			Brand:     model.Brand,
			Category:  model.Category,
			SKU:       model.SKU,
			URL:       model.URL.String(),
		})
	}

	return result
}

func ParsingModelsToDTOs(parsings []models.Parsing) []handlers.ParsingDTO {
	result := make([]handlers.ParsingDTO, 0, len(parsings))

	for _, model := range parsings {
		endDate := &model.EndDate
		if model.Status != models.StatusFinished {
			endDate = nil
		}
		result = append(result, handlers.ParsingDTO{
			Id:            model.Id,
			ParsingStatus: utils.StatusToString(model.Status),
			StartAt:       model.StartDate,
			EndAt:         endDate,
			ParsingBaseDTO: handlers.ParsingBaseDTO{
				URL:      model.URL.String(),
				Category: model.Category,
			},
		})
	}

	return result
}
