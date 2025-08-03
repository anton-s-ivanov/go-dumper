package app

import (
	"io"
	"log"
	"os"
	"update-test_server-db/internal/app/handler"
	"update-test_server-db/internal/utils/config"
	"update-test_server-db/internal/utils/files"
	"update-test_server-db/internal/utils/logging"
)

var cfg config.Configuration
var logFile *os.File
var logger logging.Logger

// Инициализировать конфиг и логгер.
func init() {
	setConfig()
	setLogger()
}

// Запустить скрипт.
func Run() {
	handler.Handle(cfg, logger)

	if logFile != nil {
		defer logFile.Close()
		defer logFile.Sync()
	}
}

// Установить конфиг.
func setConfig() {
	var err error

	cfg, err = config.Load("config.json")

	if err != nil {
		logFile, _ = files.CreateLocalFileIfNotExists("panic.log")
		log.SetOutput(logFile)
		log.Panicf("FATAL: config.json not found. %v", err)
	}
}

// Установить логгер.
func setLogger() {
	var output io.Writer
	var err error

	logOutputFilePath, found := cfg.GetString("logging:log_output_path")

	if found {
		logFile, err = files.CreateLocalFileIfNotExists(logOutputFilePath)

		if err == nil {
			output = logFile
		}
	}

	if output == nil {
		output = os.Stdout
	}

	logger = logging.NewDefaultLogger(cfg, output)
}
