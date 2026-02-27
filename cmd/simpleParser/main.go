package main

import (
	"fmt"
	"io"
	stdLog "log"
	"log/slog"
	"os"
	"os/signal"
	"simpleParser/internal/app"
	"simpleParser/internal/config"
	"simpleParser/internal/services/parser"
	lentaparser "simpleParser/internal/services/parser/lentaParser"
	"simpleParser/internal/storage/postgres"
	"syscall"
	"time"
)

func main() {
	// init config
	config := config.LoadConfig()

	// init loger
	log, logFile := SetupLoger(config.Env)
	defer logFile.Close()
	log.Info("starting logger")

	// init storage
	storage, err := postgres.NewStorage(log, config.StorageConfig)
	if err != nil {
		log.Error("can't create storage", slog.String("error", err.Error()))
		os.Exit(1)
	}
	//storage, _ := stubstorage.NewStorage(log) // STUB storage

	// init service
	parserImplement := lentaparser.New(log)
	parser, err := parser.New(log, storage, storage, parserImplement, config.ProxyConfig)
	if err != nil {
		log.Error("can't create parser service", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// init app
	application := app.New(log, *config, storage, parser)
	go application.Start()

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	signal := <-stop

	application.Stop()

	log.Info("app stopped", slog.String("reason signal", signal.String()))
}

const (
	envLocal       = "local"
	envDev         = "dev"
	envProd        = "prod"
	logFileName    = "simpleParser.log"
	logFileBigSize = 1024 * 1024
)

func SetupLoger(env string) (*slog.Logger, *os.File) {
	var log *slog.Logger

	lfInfo, err := os.Stat(logFileName)
	if err != nil {
		if !os.IsNotExist(err) {
			stdLog.Fatalf("can not create or open %s: %s", logFileName, err.Error())
		}
	}

	if !os.IsNotExist(err) && lfInfo.Size() > logFileBigSize {
		newName := "before_" + time.Now().Local().Format(time.DateTime) + "_" + logFileName
		err = os.Rename(logFileName, newName)
		if err != nil {
			stdLog.Fatalf("can not rename %s", logFileName)
		}
	}

	logFile, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		stdLog.Fatalf("can not create or open %s: %s", logFileName, err.Error())
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)

	switch env {
	case envProd:
		log = slog.New(slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{Level: slog.LevelInfo}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envLocal:
		fallthrough
	default:
		log = slog.New(slog.NewTextHandler(multiWriter, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}

	fmt.Fprintln(logFile, "\n\n\nNew Session\n=====================================================")

	return log, logFile
}
