package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"simpleParser/internal/config"
	"simpleParser/internal/domain/filter"
	"simpleParser/internal/domain/models"
	"simpleParser/internal/domain/types/price"
	"simpleParser/internal/domain/utils"
	domainUtils "simpleParser/internal/domain/utils"
	"simpleParser/internal/storage"
	storageUtils "simpleParser/internal/storage/utils"
	"time"

	_ "github.com/lib/pq"
)

type Storage struct {
	log *slog.Logger
	db  *sql.DB
}

func NewStorage(log *slog.Logger, cfg config.StorageConfig) (*Storage, error) {
	const logPrefix = "postgres.Storage.NewStorage"
	l := log.With(
		slog.String("where", logPrefix),
	)

	connectionStr := "postgres://" + cfg.StorageUser + ":" + cfg.StoragePassword +
		"@" + cfg.StorageHost + ":" + cfg.StoragePort +
		"/" + cfg.StorageDB +
		"?sslmode=disable"

	l.Debug("Create new psql conn", slog.String("str", connectionStr))

	db, err := sql.Open("postgres", connectionStr)
	if err != nil {

		return nil, fmt.Errorf("can't open storage %s", err)
	}

	l.Info("Postgres connected", slog.String("host", cfg.StorageHost), slog.String("port", cfg.StoragePort))

	return &Storage{log: log, db: db}, nil
}

// IParsingStorage
func (s *Storage) CreateParsing(parsing models.Parsing) (models.Parsing, error) {
	const logPrefix = "postgres.Storage.CreateParsing"
	log := s.log.With(
		slog.String("where", logPrefix),
	)
	log.Info("Creare parsing", storageUtils.ParsingToSlog(parsing))

	tx, err := s.db.Begin()
	if err != nil {
		log.Error("Can not create transaction", slog.String("err", err.Error()))
		return models.Parsing{}, err
	} else { // transaction
		query, err := tx.Prepare(`
		INSERT INTO
		parsings(
			status,
			url,
			category,
			start_date
		)
		VALUES
		($1, $2, $3, $4)
		RETURNING id
		`)
		if err != nil {
			tx.Rollback()
			return models.Parsing{}, fmt.Errorf("INSERT error %s", err)
		}

		var newId int64
		err = query.QueryRow(
			utils.StatusToString(parsing.Status),
			parsing.URL.String(),
			parsing.Category,
			parsing.StartDate,
		).Scan(&newId)
		if err != nil {
			tx.Rollback()
			log.Error("Error inserting parsing", storageUtils.ParsingToSlog(parsing))
			return models.Parsing{}, fmt.Errorf("INSERT error %s", err)
		}

		err = tx.Commit()
		if err != nil {
			log.Error("error commit transaction", slog.String("err", err.Error()))
			return models.Parsing{}, fmt.Errorf("error commit transaction %s", err)
		}

		log.Info("Creare parsing success!", storageUtils.ParsingToSlog(parsing))

		parsing.Id = newId
	} // end transaction

	return parsing, nil
}

// IParsingStorage
func (s *Storage) GetParsing(id int64) (models.Parsing, error) {
	const logPrefix = "postgres.Storage.GetParsing"
	log := s.log.With(
		slog.String("where", logPrefix),
	)
	log.Info("Get parsing info", slog.Int64("parsing_id", id))

	query, err := s.db.Prepare(`
	SELECT 
	id,
	status,
	url, 
	category,
	start_date,
	end_date
	FROM parsings
	WHERE id = $1
	`)

	if err != nil {
		return models.Parsing{}, fmt.Errorf("SELECT error %s", err)
	}

	result := models.Parsing{}

	var statusStr string
	var urlStr string
	var endDate *time.Time
	err = query.QueryRow(id).Scan(
		&result.Id,
		&statusStr,
		&urlStr,
		&result.Category,
		&result.StartDate,
		&endDate,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Info("SELECT Query error", slog.String("err", storage.ErrorParsingNotFound.Error()))
			return models.Parsing{}, storage.ErrorParsingNotFound
		} else {
			log.Error("SELECT Query error", slog.String("err", err.Error()))
			return models.Parsing{}, err
		}
	}
	result.Status = domainUtils.StatusFromString(statusStr)
	url, err := url.Parse(urlStr)
	if err != nil {
		log.Error("Error parse url")
		return models.Parsing{}, err
	}
	result.URL = *url
	if endDate != nil {
		result.EndDate = *endDate
	}

	return result, nil
}

// IParsingStorage
func (s *Storage) UpdateParsingStatus(id int64, status models.ParsingStatus) (models.Parsing, error) {
	const logPrefix = "postgres.Storage.UpdateParsingStatus"
	log := s.log.With(
		slog.String("where", logPrefix),
	)
	log.Info("Update parsing status", slog.Int64("parsing_id", id), slog.String("new_status", domainUtils.StatusToString(status)))

	result := models.Parsing{}

	tx, err := s.db.Begin()
	if err != nil {
		log.Error("Can not create transaction", slog.String("err", err.Error()))
		return models.Parsing{}, err
	} else { // transaction
		query, err := tx.Prepare(`
		UPDATE parsings
		SET 
		status = $2,
		end_date = $3
		WHERE id = $1
		RETURNING id, status, url, category, start_date, end_date;
		`)
		if err != nil {
			tx.Rollback()
			log.Error("PDATE error", slog.String("err", err.Error()))
			return models.Parsing{}, fmt.Errorf("UPDATE error %s", err)
		}

		newStatusStr := domainUtils.StatusToString(status)
		tmp := time.Now()
		newEndDate := &tmp
		var urlStr string
		if status != models.StatusFinished {
			newEndDate = nil
		}
		err = query.QueryRow(
			id,
			newStatusStr,
			newEndDate,
		).Scan(
			&result.Id,
			&newStatusStr,
			&urlStr,
			&result.Category,
			&result.StartDate,
			&newEndDate,
		)
		if err != nil {
			tx.Rollback()
			if errors.Is(err, sql.ErrNoRows) {
				log.Info("UPDATE Query error", slog.String("err", storage.ErrorParsingNotFound.Error()))
				return models.Parsing{}, storage.ErrorParsingNotFound
			} else {
				log.Error("Error update parsing",
					slog.Int64("parsing_id", id),
					slog.String("new_status", domainUtils.StatusToString(status)),
					slog.String("err", err.Error()),
				)
				return models.Parsing{}, fmt.Errorf("UPDATE error %s", err)
			}
		}
		result.Status = domainUtils.StatusFromString(newStatusStr)
		url, err := url.Parse(urlStr)
		if err != nil {
			log.Error("Error parse url")
			return models.Parsing{}, err
		}
		result.URL = *url
		if newEndDate != nil {
			result.EndDate = *newEndDate
		}

		err = tx.Commit()
		if err != nil {
			log.Error("error commit transaction", slog.String("err", err.Error()))
			return models.Parsing{}, fmt.Errorf("error commit transaction %s", err)
		}

		log.Info("Update parsing success!", storageUtils.ParsingToSlog(result))

	} // end transaction

	return result, nil
}

// IParsingStorage
func (s *Storage) GetParsingList() ([]models.Parsing, error) {
	const logPrefix = "postgres.Storage.GetParsingList"
	log := s.log.With(
		slog.String("where", logPrefix),
	)
	log.Info("Get parsing info list")

	query, err := s.db.Prepare(`
	SELECT 
	id,
	status,
	url, 
	category,
	start_date,
	end_date
	FROM parsings;
	`)

	if err != nil {
		return []models.Parsing{}, fmt.Errorf("SELECT error %s", err)
	}

	result := []models.Parsing{}

	rows, err := query.Query()
	if err != nil {
		log.Error("SELECT Query error", slog.String("err", err.Error()))
		return []models.Parsing{}, err

	}

	for rows.Next() {
		pars := models.Parsing{}

		var statusStr string
		var urlStr string
		var endDate *time.Time
		err := rows.Scan(
			&pars.Id,
			&statusStr,
			&urlStr,
			&pars.Category,
			&pars.StartDate,
			&endDate,
		)
		if err != nil {
			log.Error("Error parse parsings")
			return []models.Parsing{}, err
		}
		pars.Status = domainUtils.StatusFromString(statusStr)
		url, err := url.Parse(urlStr)
		if err != nil {
			log.Error("Error parse url")
			return []models.Parsing{}, err
		}
		pars.URL = *url
		if endDate != nil {
			pars.EndDate = *endDate
		}

		result = append(result, pars)
	}

	return result, nil
}

// IProductsStorage
func (s *Storage) CreateProducts(product []models.Product) ([]int64, error) {
	const logPrefix = "postgres.Storage.CreateProducts"
	log := s.log.With(
		slog.String("where", logPrefix),
	)
	log.Info("Create products", slog.Int("product count", len(product)))

	tx, err := s.db.Begin()
	if err != nil {
		log.Error("Can not create transaction", slog.String("err", err.Error()))
		return []int64{}, err
	} else { // transaction

		queryStr := `
		INSERT INTO
		products(
			parsing_id,
			name,
			price,
			brand,
			category,
			sku,
			url
		)
		VALUES

		`

		isFirstValue := true
		setIndex := 1
		setParams := []any{}
		for _, p := range product {
			if !isFirstValue {
				queryStr += ",\n"
			} else {
				isFirstValue = false
			}
			queryStr += fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d)",
				setIndex,
				setIndex+1,
				setIndex+2,
				setIndex+3,
				setIndex+4,
				setIndex+5,
				setIndex+6,
			)
			setIndex += 7

			setParams = append(setParams, &p.ParsingId)
			setParams = append(setParams, &p.Name)
			kopecks := p.Price.FullPriceKopecks()
			setParams = append(setParams, &kopecks)
			setParams = append(setParams, &p.Brand)
			setParams = append(setParams, &p.Category)
			setParams = append(setParams, &p.SKU)
			urlStr := p.URL.String()
			setParams = append(setParams, &urlStr)
		}
		queryStr += "\n"
		queryStr += "RETURNING id;"

		log.Debug("Buildet query", slog.String("query", queryStr))

		query, err := s.db.Prepare(queryStr)
		if err != nil {
			tx.Rollback()
			return []int64{}, fmt.Errorf("INSERT error %s", err)
		}

		rows, err := query.Query(setParams...)
		if err != nil {
			tx.Rollback()
			log.Error("Error inserting products", slog.String("err", err.Error()))
			return []int64{}, fmt.Errorf("INSERT error %s", err)
		}

		var resultIdes []int64
		for rows.Next() {

			var insertId int64
			err := rows.Scan(&insertId)
			if err != nil {
				log.Error("Error parse id", slog.String("err", err.Error()))
				return []int64{}, err
			}

			resultIdes = append(resultIdes, insertId)
		}

		err = tx.Commit()
		if err != nil {
			log.Error("error commit transaction", slog.String("err", err.Error()))
			return []int64{}, fmt.Errorf("error commit transaction %s", err)
		}

		log.Debug("Creare products success!", slog.String("ides", fmt.Sprintf("%v", resultIdes)))

		return resultIdes, nil
	} // end transaction
}

// IProductsStorage
func (s *Storage) GetProducts(idParsing int64, filter filter.QueryProductFilter) ([]models.Product, error) {
	const logPrefix = "postgres.Storage.GetProducts"
	log := s.log.With(
		slog.String("where", logPrefix),
		slog.Int64("parsing id", idParsing),
	)
	log.Info("Get products with filter", slog.String("filter", fmt.Sprintf("%#v", filter)))

	// Check Parsing
	query, err := s.db.Prepare(`
		SELECT status 
		FROM parsings
		WHERE id=$1;
		`)
	if err != nil {
		log.Error("SELECT Query error", slog.String("err", err.Error()))
		return []models.Product{}, err
	}

	var statusStr string
	err = query.QueryRow(idParsing).Scan(&statusStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Info("Error ", slog.String("err", storage.ErrorParsingNotFound.Error()))
			return []models.Product{}, storage.ErrorParsingNotFound
		} else {
			log.Error("Error check parsing exists", slog.String("err", err.Error()))
			return []models.Product{}, err
		}
	}
	if domainUtils.StatusFromString(statusStr) != models.StatusFinished {
		if domainUtils.StatusFromString(statusStr) == models.StatusRunning {
			log.Info("Parsing is still running")
			return []models.Product{}, storage.ErrorParsingIsRunning
		} else {
			log.Error("Invalid parsing status")
			return []models.Product{}, fmt.Errorf("Invalid parsing status")
		}
	}

	strQuery := `
	SELECT 
	id,
	parsing_id,
	name,
	price,
	brand,
	category,
	sku,
	url
	FROM
	products
	WHERE
	parsing_id=$1
	`
	setParams := []any{}
	setParams = append(setParams, &filter.ParsingId)

	if filter.Brand != "" {
		strQuery += " AND\n"
		filter.Brand = fmt.Sprintf("%%%s%%", filter.Brand)
		setParams = append(setParams, &filter.Brand)
		strQuery += fmt.Sprintf("brand ILIKE $%d", len(setParams))
	}

	if filter.Category != "" {
		strQuery += " AND\n"
		filter.Category = fmt.Sprintf("%%%s%%", filter.Category)
		setParams = append(setParams, &filter.Category)
		strQuery += fmt.Sprintf("category ILIKE $%d", len(setParams))
	}

	if filter.Name != "" {
		strQuery += " AND\n"
		filter.Name = fmt.Sprintf("%%%s%%", filter.Name)
		setParams = append(setParams, &filter.Name)
		strQuery += fmt.Sprintf("name ILIKE $%d", len(setParams))
	}

	//filter.MinPrice задан всегда как 0
	strQuery += " AND\n"
	setParams = append(setParams, &filter.MinPrice)
	strQuery += fmt.Sprintf("price >= $%d", len(setParams))

	if filter.MaxPrice > 0 {
		strQuery += " AND\n"
		setParams = append(setParams, &filter.MaxPrice)
		strQuery += fmt.Sprintf("price <= $%d", len(setParams))
	}
	strQuery += ";"

	log.Debug("Buildet query", slog.String("query", strQuery))

	query, err = s.db.Prepare(strQuery)
	if err != nil {
		log.Error("SELECT error", slog.String("err", err.Error()))
		return []models.Product{}, fmt.Errorf("SELECT error %s", err)
	}

	rows, err := query.Query(setParams...)
	if err != nil {
		log.Error("Error select with filter", slog.String("err", err.Error()))
		return []models.Product{}, err
	}
	defer rows.Close()

	result := []models.Product{}
	for rows.Next() {
		prod := models.Product{}

		var urlStr string
		var priceInt int64
		err := rows.Scan(
			&prod.Id,
			&prod.ParsingId,
			&prod.Name,
			&priceInt,
			&prod.Brand,
			&prod.Category,
			&prod.SKU,
			&urlStr,
		)
		if err != nil {
			log.Error("Error parse product")
			return []models.Product{}, err
		}
		url, err := url.Parse(urlStr)
		if err != nil {
			log.Error("Error parse url")
			return []models.Product{}, err
		}
		prod.URL = *url
		prod.Price = price.Price{FullPrice: uint(priceInt)}

		result = append(result, prod)
	}

	log.Debug("result", slog.String("res", fmt.Sprintf("%v", result)))

	return result, nil
}
