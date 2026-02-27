package handlers

import (
	"errors"
	"fmt"
	"net/url"
	"simpleParser/internal/domain/filter"
	"simpleParser/internal/domain/types/price"
	"strconv"
	"time"
)

var ErrorQueryParsingIdIsEmpty = errors.New("empty query parametr parsing_id, is required")

type ErrorDTO struct {
	Error string `json:"error"`
}

type ParsingBaseDTO struct {
	URL      string `json:"url"`
	Category string `json:"category"`
}

type ParsingRequestDTO = ParsingBaseDTO

type ParsingDTO struct {
	Id            int64      `json:"id"`
	ParsingStatus string     `json:"status"`
	StartAt       time.Time  `json:"start_at"`
	EndAt         *time.Time `json:"end_at,omitempty"`
	ParsingBaseDTO
}

type ParsingResponceDTO = ParsingDTO

type ProductsDTO struct {
	Id        int64       `json:"id"`
	ParsingId int64       `json:"parsing_id"`
	Name      string      `json:"name"`
	Price     price.Price `json:"price"`
	Brand     string      `json:"brand"`
	Category  string      `json:"category"`
	SKU       *string     `json:"sku,omitempty"`
	URL       string      `json:"url"`
}

func ParseQueryFilter(url *url.URL) (filter.QueryProductFilter, error) {

	resultFilter := filter.QueryProductFilter{}

	if parsingIdStr := url.Query().Get("parsing_id"); parsingIdStr != "" {
		parsingId, err := strconv.ParseInt(parsingIdStr, 10, 64)
		if err != nil {
			return filter.QueryProductFilter{}, err
		}
		resultFilter.ParsingId = parsingId
	} else {
		return filter.QueryProductFilter{}, ErrorQueryParsingIdIsEmpty
	}

	if categoryStr := url.Query().Get("category"); categoryStr != "" {
		resultFilter.Category = categoryStr
	}

	if brandStr := url.Query().Get("brand"); brandStr != "" {
		resultFilter.Brand = brandStr
	}

	if categoryStr := url.Query().Get("category"); categoryStr != "" {
		resultFilter.Category = categoryStr
	}

	if nameStr := url.Query().Get("name"); nameStr != "" {
		resultFilter.Name = nameStr
	}

	if minPriceStr := url.Query().Get("min_price"); minPriceStr != "" {
		parsingPrice, err := strconv.ParseInt(minPriceStr, 10, 64)
		if err != nil {
			return filter.QueryProductFilter{}, err
		}
		resultFilter.MinPrice = int(parsingPrice)
	}

	if maxPriceStr := url.Query().Get("max_price"); maxPriceStr != "" {
		parsingPrice, err := strconv.ParseInt(maxPriceStr, 10, 64)
		if err != nil {
			return filter.QueryProductFilter{}, err
		}
		resultFilter.MaxPrice = int(parsingPrice)

		if resultFilter.MaxPrice < resultFilter.MinPrice {
			return filter.QueryProductFilter{}, fmt.Errorf("max_price must be >= min_price")
		}
	}

	if priceStr := url.Query().Get("price"); priceStr != "" {
		parsingPrice, err := strconv.ParseInt(priceStr, 10, 64)
		if err != nil {
			return filter.QueryProductFilter{}, err
		}
		resultFilter.MinPrice = int(parsingPrice)
		resultFilter.MaxPrice = int(parsingPrice)
	}

	return resultFilter, nil
}
