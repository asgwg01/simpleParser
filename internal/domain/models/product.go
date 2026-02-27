package models

import (
	"net/url"
	"simpleParser/internal/domain/types/price"
)

type Product struct {
	Id        int64
	ParsingId int64
	Name      string
	Price     price.Price
	Brand     string
	Category  string
	SKU       *string
	URL       url.URL
}
