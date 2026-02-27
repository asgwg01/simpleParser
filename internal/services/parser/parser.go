package parser

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"simpleParser/internal/config"
	"simpleParser/internal/domain/filter"
	"simpleParser/internal/domain/models"
	"simpleParser/internal/storage"
	"strconv"
	"time"
)

var ErrorParsingNotFound = errors.New("parsing not found")
var ErrorParsingIsRunning = errors.New("parsing still running")

type ParserService struct {
	log             *slog.Logger
	parsingStorage  storage.IParsingStorage
	productsStorage storage.IProductsStorage
	parserImplement ISiteParser
	proxyClient     *http.Client
}

type IParserService interface {
	StartParsing(url url.URL, category string) (models.Parsing, error)
	GetParsingInfo(id int64) (models.Parsing, error)
	GetParsingInfos() ([]models.Parsing, error)
	GetParsingResults(filter filter.QueryProductFilter) ([]models.Product, error)
	Parse(id int64, url url.URL, category string)
}

func New(
	log *slog.Logger,
	parsingStorage storage.IParsingStorage,
	productsStorage storage.IProductsStorage,
	parserImplement ISiteParser,
	proxyCfg config.ProxyConfig,
) (*ParserService, error) {
	service := ParserService{
		log:             log,
		parsingStorage:  parsingStorage,
		productsStorage: productsStorage,
		parserImplement: parserImplement,
	}

	// proxyClient, err := proxy.CreateProxyClient(proxyCfg)
	// if err != nil {
	// 	log.Error("failed create proxy", slog.String("err", err.Error()))
	// 	return nil, err

	// }

	simpclient := &http.Client{}

	service.proxyClient = simpclient

	return &service, nil
}

func (a *ParserService) Parse(id int64, url url.URL, category string) {
	const logPrefix = "parser.Parse"
	log := a.log.With(
		slog.String("where", logPrefix),
		slog.String("url", url.String()),
		slog.String("category", category),
	)
	log.Info("Start parse site")

	//url is not needed !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!

	products, err := a.parserImplement.Parse(a.proxyClient, id, category)
	if err != nil {
		log.Error("failed parse site", slog.String("err", err.Error()))
	}

	_, err = a.productsStorage.CreateProducts(products)
	if err != nil {
		log.Error("failed create products", slog.String("err", err.Error()))
	}

	_, err = a.parsingStorage.UpdateParsingStatus(id, models.StatusFinished)
	if err != nil {
		log.Error("failed update parsing", slog.String("err", err.Error()))
	}

	log.Info("End parse site")

	//return []models.Product{}, nil
}

func (a *ParserService) StartParsing(
	url url.URL,
	category string,
) (models.Parsing, error) {
	const logPrefix = "parser.StartParse"
	log := a.log.With(
		slog.String("where", logPrefix),
		slog.String("url", url.String()),
		slog.String("category", category),
	)
	log.Info("Start parse site")

	model := models.Parsing{
		Status:    models.StatusRunning,
		URL:       url,
		Category:  category,
		StartDate: time.Now(),
	}

	createdModel, err := a.parsingStorage.CreateParsing(model)
	if err != nil {
		log.Error("Failed create parsing", slog.String("err", err.Error()))
		return models.Parsing{}, err
	}

	go a.Parse(createdModel.Id, url, category)

	return createdModel, nil
}

func (a *ParserService) GetParsingInfo(id int64) (models.Parsing, error) {
	const logPrefix = "parser.GetParsingInfo"
	log := a.log.With(
		slog.String("where", logPrefix),
		slog.String("id", strconv.Itoa(int(id))),
	)
	log.Info("GetParsingInfo")

	parsingModel, err := a.parsingStorage.GetParsing(id)
	if err != nil {
		if errors.Is(err, storage.ErrorParsingNotFound) {
			log.Error("Parsing not found")
			return models.Parsing{}, ErrorParsingNotFound
		} else {
			log.Error("Failed get parsing info", slog.String("err", err.Error()))
			return models.Parsing{}, err
		}
	}

	return parsingModel, nil
}

func (a *ParserService) GetParsingResults(filter filter.QueryProductFilter) ([]models.Product, error) {
	const logPrefix = "parser.GetParsingResults"
	log := a.log.With(
		slog.String("where", logPrefix),
		slog.String("filter", fmt.Sprintf("%#v", filter)),
	)
	log.Info("GetParsingResults")

	parsingModel, err := a.productsStorage.GetProducts(filter.ParsingId, filter)
	if err != nil {
		if errors.Is(err, storage.ErrorParsingNotFound) {
			log.Error("Parsing not found")
			return []models.Product{}, ErrorParsingNotFound
		} else if errors.Is(err, storage.ErrorParsingIsRunning) {
			log.Error("Parsing is still running")
			return []models.Product{}, ErrorParsingIsRunning
		} else {
			log.Error("Failed get products", slog.String("err", err.Error()))
			return []models.Product{}, err
		}
	}

	return parsingModel, nil
}

func (a *ParserService) GetParsingInfos() ([]models.Parsing, error) {
	const logPrefix = "parser.GetParsingInfos"
	log := a.log.With(
		slog.String("where", logPrefix),
	)
	log.Info("Get info")

	parsings, err := a.parsingStorage.GetParsingList()
	if err != nil {
		log.Error("Failed get parsings", slog.String("err", err.Error()))
		return []models.Parsing{}, err
	}

	return parsings, nil
}
