package lentaparser

import (
	"fmt"
	"log/slog"
	"net/http"
	"simpleParser/internal/domain/models"
)

type LentaParser struct {
	log *slog.Logger
}

func New(
	log *slog.Logger,
) *LentaParser {
	return &LentaParser{
		log: log,
	}
}

func (lp *LentaParser) Parse(client *http.Client, parsingId int64, category string) ([]models.Product, error) {
	const logPrefix = "parser.LentaParser.Parse"
	log := lp.log.With(
		slog.String("where", logPrefix),
		slog.Int64("parsingId", parsingId),
		slog.String("category", category),
	)

	log.Info("Start scan lenta")

	const CATALOG_URL = "https://lenta.com/catalog/"
	const ITEMS_URL = ""
	/*
	   req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.sourceURL, http.NoBody)
	   		if err != nil {
	   			b.logger.Error(fmt.Errorf("creating http req: %w", err).Error())
	   			b.cancel()
	   			return
	   		}

	   		res, err := b.httpClient.Do(req)
	   		if err != nil {
	   			b.logger.Error(fmt.Errorf("getting brands: %w", err).Error())
	   			b.cancel()
	   			return
	   		}

	   		defer res.Body.Close()
	*/
	// получаем каталог и определяем id категории
	req, err := http.NewRequest("GET", CATALOG_URL, nil)
	if err != nil {
		fmt.Println("!!!!!!!!!!!!1", err)
		return nil, err
	}

	// Добавляем заголовки для имитации браузера
	//req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko)")
	//req.Header.Set("Accept", "application/json")
	//req.Header.Set("Accept-Language", "ru-RU,ru;q=0.8,en-US;q=0.5,en;q=0.3")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("!!!!!!!!!!!!2", err)
		return nil, err
	}
	defer resp.Body.Close()

	fmt.Println("!!!!!!!!!!!!", resp.StatusCode)
	fmt.Println(resp.Body)
	fmt.Println("!!!!!!!!!!!!", resp.StatusCode)

	return []models.Product{}, nil
}
