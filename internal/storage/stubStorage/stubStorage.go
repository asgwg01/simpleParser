package stubstorage

import (
	"fmt"
	"log/slog"
	"simpleParser/internal/domain/filter"
	"simpleParser/internal/domain/models"
	"simpleParser/internal/domain/utils"
)

type Storage struct {
	log *slog.Logger
}

func NewStorage(log *slog.Logger) (*Storage, error) {
	l := log.With(
		slog.String("STUB!", "stubStorage"),
	)
	return &Storage{log: l}, nil
}

/*
type IParsingStorage interface {
	CreateParsing(parsing models.Parsing) (models.Parsing, error)
	GetParsing(id int64) (models.Parsing, error)
	UpdateParsingStatus(id int64, status models.ParsingStatus) (models.Parsing, error)
	GetParsingList() ([]models.Parsing, error)
}

type IProductsStorage interface {
	CreateProducts(product []models.Product) ([]int64, error)
	GetProducts(idParsing int64, filter filter.QueryProductFilter) ([]models.Product, error)
}

*/

func (s *Storage) CreateParsing(parsing models.Parsing) (models.Parsing, error) {
	const logPrefix = "stubstorage.Storage.CreateParsing"
	log := s.log.With(
		slog.String("where", logPrefix),
	)

	log.Info("Call STUB", slog.Int64("Parsing id", parsing.Id))

	return models.Parsing{}, nil
}
func (s *Storage) GetParsing(id int64) (models.Parsing, error) {
	const logPrefix = "stubstorage.Storage.GetParsing"
	log := s.log.With(
		slog.String("where", logPrefix),
	)

	log.Info("Call STUB", slog.Int64("Parsing id", id))

	return models.Parsing{}, nil
}

func (s *Storage) UpdateParsingStatus(id int64, status models.ParsingStatus) (models.Parsing, error) {
	const logPrefix = "stubstorage.Storage.UpdateParsingStatus"
	log := s.log.With(
		slog.String("where", logPrefix),
	)

	log.Info("Call STUB", slog.Int64("Parsing id", id), slog.String("new status", utils.StatusToString(status)))

	return models.Parsing{}, nil
}
func (s *Storage) GetParsingList() ([]models.Parsing, error) {
	const logPrefix = "stubstorage.Storage.GetParsingList"
	log := s.log.With(
		slog.String("where", logPrefix),
	)

	log.Info("Call STUB")

	return []models.Parsing{}, nil
}

func (s *Storage) CreateProducts(product []models.Product) ([]int64, error) {
	const logPrefix = "stubstorage.Storage.CreateProducts"
	log := s.log.With(
		slog.String("where", logPrefix),
	)

	log.Info("Call STUB", slog.Int("Products count", len(product)))

	return []int64{}, nil
}
func (s *Storage) GetProducts(idParsing int64, filter filter.QueryProductFilter) ([]models.Product, error) {
	const logPrefix = "stubstorage.Storage.GetProducts"
	log := s.log.With(
		slog.String("where", logPrefix),
		slog.String("filter", fmt.Sprintf("%v", filter)),
	)

	log.Info("Call STUB")

	return []models.Product{}, nil
}
