package parser

import (
	"net/http"
	"simpleParser/internal/domain/models"
)

type ISiteParser interface {
	Parse(client *http.Client, parsingId int64, category string) ([]models.Product, error)
}
