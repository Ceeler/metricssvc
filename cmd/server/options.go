package main

import (
	"flag"
	"os"

	"github.com/Ceeler/metricssvc/internal/logger"
	"go.uber.org/zap"
)

const _defaultAddress = "localhost:8080"

type options struct {
	address string
}

func parseOptions() *options {
	ops := &options{}

	flag.StringVar(&ops.address, "a", _defaultAddress, "Address and port of server")
	flag.Parse()

	if address, ok := os.LookupEnv("ADDRESS"); ok {
		logger.Get().Info("Used ENV variable ADDRESS", zap.String("ADDRESS", address))
		ops.address = address
	} else if flag.Lookup("a") != nil {
		logger.Get().Info("Used flag variable -a", zap.String("-a", ops.address))
	}

	return ops
}
