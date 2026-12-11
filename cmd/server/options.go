package main

import (
	"flag"
	"os"
	"strconv"

	"github.com/Ceeler/metricssvc/internal/logger"
	"go.uber.org/zap"
)

const (
	_defaultAddress       = "localhost:8080"
	_defaultStoreInterval = 300
)

type options struct {
	address       string
	storeInterval int
	restoreFile   string
	restore       bool
	databaseDSN   string
}

func parseOptions() *options {
	log := logger.Get()
	ops := &options{}

	flag.StringVar(&ops.address, "a", _defaultAddress, "Address and port of server")
	flag.IntVar(&ops.storeInterval, "i", _defaultStoreInterval, "Time to store backup, 0 is synchronous save")
	flag.StringVar(&ops.restoreFile, "f", "", "File to store or restore backup, default ./metrics.json")
	flag.BoolVar(&ops.restore, "r", false, "Should restore values from file?")
	flag.StringVar(&ops.databaseDSN, "d", "", "Should restore values from file?")

	flag.Parse()

	if address, ok := os.LookupEnv("ADDRESS"); ok {
		log.Info("Used ENV variable ADDRESS", zap.String("ADDRESS", address))
		ops.address = address
	}

	if storeInterval, ok := os.LookupEnv("STORE_INTERVAL"); ok {
		log.Info("Used ENV variable STORE_INTERVAL", zap.String("STORE_INTERVAL", storeInterval))
		i, err := strconv.Atoi(storeInterval)
		if err != nil {
			logger.Get().Fatal("Invalid ENV variable STORE_INTERVAL", zap.Error(err))
		}
		ops.storeInterval = i
	}

	if restoreFile, ok := os.LookupEnv("FILE_STORAGE_PATH"); ok {
		log.Info("Used ENV variable FILE_STORAGE_PATH", zap.String("FILE_STORAGE_PATH", restoreFile))
		ops.restoreFile = restoreFile
	}

	if restore, ok := os.LookupEnv("RESTORE"); ok {
		log.Info("Used ENV variable RESTORE", zap.String("RESTORE", restore))
		r, err := strconv.ParseBool(restore)
		if err != nil {
			logger.Get().Fatal("Invalid ENV variable RESTORE", zap.Error(err))
		}
		ops.restore = r
	}

	if dsn, ok := os.LookupEnv("DATABASE_DSN"); ok {
		log.Info("Used ENV variable DATABASE_DSN", zap.String("DATABASE_DSN", dsn))
		ops.databaseDSN = dsn
	}

	flag.Visit(func(fl *flag.Flag) {
		log.Info("Used flag variable",
			zap.String("flag", fl.Name),
			zap.Stringer("value", fl.Value))
	})

	return ops
}
