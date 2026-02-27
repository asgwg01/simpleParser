package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"simpleParser/internal/config"
	"simpleParser/internal/http/handlers/parsings/create"
	"simpleParser/internal/http/handlers/parsings/get"
	parsingList "simpleParser/internal/http/handlers/parsings/list"
	productList "simpleParser/internal/http/handlers/products/list"
	"simpleParser/internal/services/parser"
	"simpleParser/internal/storage"

	"github.com/gorilla/mux"
)

type App struct {
	log     *slog.Logger
	server  *http.Server
	storage storage.IProductsStorage
}

func New(log *slog.Logger, cfg config.Config, storage storage.IProductsStorage, parser parser.IParserService) *App {

	router := mux.NewRouter()
	router.HandleFunc("/parsings", create.NewHandler(log, parser)).Methods("POST")     // start parsing
	router.HandleFunc("/parsings/{id}", get.NewHandler(log, parser)).Methods("GET")    // get parsing info
	router.HandleFunc("/parsings", parsingList.NewHandler(log, parser)).Methods("GET") // get parsing info
	router.HandleFunc("/products", productList.NewHandler(log, parser)).Methods("GET") // get parsing results (products)

	server := &http.Server{
		Addr:         cfg.ServerConfig.Addres,
		Handler:      router,
		ReadTimeout:  cfg.ServerConfig.Timeout,
		WriteTimeout: cfg.ServerConfig.Timeout,
		IdleTimeout:  cfg.ServerConfig.IdleTimeout,
	}

	return &App{
		log:     log,
		server:  server,
		storage: storage,
	}
}

func (a *App) Start() {
	const logPrefix = "app.Start"
	log := a.log.With(
		slog.String("where", logPrefix),
		slog.String("host", a.server.Addr),
	)

	log.Info("start server")
	if err := a.server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			log.Info("server is stoped")
		} else {
			log.Error("server error", slog.String("error", err.Error()))
		}
	}
}

func (a *App) Stop() {
	const logPrefix = "app.Stop"
	log := a.log.With(
		slog.String("where", logPrefix),
	)

	log.Info("server stoping")

	if err := a.server.Shutdown(context.Background()); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			// log.Info("server is stoped")
			// will be printed in app.Start
		} else {
			log.Error("server error", slog.String("error", err.Error()))
		}
	}

}
