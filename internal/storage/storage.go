package storage

import (
	"errors"
	"simpleParser/internal/domain/filter"
	"simpleParser/internal/domain/models"
)

var (
	ErrorProductAlreadyExist = errors.New("product already exist")
	ErrorParsingAlreadyExist = errors.New("parsing already exist")
	ErrorParsingNotFound     = errors.New("parsing not found")
	ErrorParsingIsRunning    = errors.New("parsing is still running")
)

type IParsingStorage interface {
	CreateParsing(parsing models.Parsing) (models.Parsing, error)
	GetParsing(id int64) (models.Parsing, error)
	UpdateParsingStatus(id int64, status models.ParsingStatus) (models.Parsing, error)
	GetParsingList() ([]models.Parsing, error)
}

type IParsingCreator interface {
	CreateParsing(parsing models.Parsing) (models.Product, error)
}

type IParsingGeter interface {
	GetParsing(id int64) (models.Product, error)
	GetParsingList() ([]models.Product, error)
}

type IProductsStorage interface {
	CreateProducts(product []models.Product) ([]int64, error)
	GetProducts(idParsing int64, filter filter.QueryProductFilter) ([]models.Product, error)
}

type IProductsCreator interface {
	CreateProducts(product []models.Product) ([]int64, error)
}

type IProductsGeter interface {
	GetProducts(idParsing int64, filter filter.QueryProductFilter) ([]models.Product, error)
}
