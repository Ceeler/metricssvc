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
}

func parseOptions() *options {
	ops := &options{}

	flag.StringVar(&ops.address, "a", _defaultAddress, "Address and port of server")
	flag.IntVar(&ops.storeInterval, "i", _defaultStoreInterval, "Time to store backup, 0 is synchronous save")
	flag.StringVar(&ops.restoreFile, "f", "", "File to store or restore backup, default ./metrics.json")
	flag.BoolVar(&ops.restore, "r", false, "Should restore values from file?")

	flag.Parse()

	if address, ok := os.LookupEnv("ADDRESS"); ok {
		logger.Get().Info("Used ENV variable ADDRESS", zap.String("ADDRESS", address))
		ops.address = address
	} else if flag.Lookup("a") != nil {
		logger.Get().Info("Used flag variable -a", zap.String("-a", ops.address))
	}

	if storeInterval, ok := os.LookupEnv("STORE_INTERVAL"); ok {
		logger.Get().Info("Used ENV variable STORE_INTERVAL", zap.String("STORE_INTERVAL", storeInterval))
		i, err := strconv.Atoi(storeInterval)
		if err != nil {
			logger.Get().Fatal("Invalid ENV variable STORE_INTERVAL", zap.Error(err))
		}
		ops.storeInterval = i
	} else if flag.Lookup("i") != nil {
		logger.Get().Info("Used flag variable -i", zap.Int("-i", ops.storeInterval))
	}

	if restoreFile, ok := os.LookupEnv("FILE_STORAGE_PATH"); ok {
		logger.Get().Info("Used ENV variable FILE_STORAGE_PATH", zap.String("FILE_STORAGE_PATH", restoreFile))
		ops.restoreFile = restoreFile
	} else if flag.Lookup("f") != nil {
		logger.Get().Info("Used flag variable -f", zap.String("-f", ops.restoreFile))
	}

	if restore, ok := os.LookupEnv("RESTORE"); ok {
		logger.Get().Info("Used ENV variable RESTORE", zap.String("RESTORE", restore))
		r, err := strconv.ParseBool(restore)
		if err != nil {
			logger.Get().Fatal("Invalid ENV variable RESTORE", zap.Error(err))
		}
		ops.restore = r
	} else if flag.Lookup("r") != nil {
		logger.Get().Info("Used flag variable -r", zap.Bool("-r", ops.restore))
	}

	return ops
}
