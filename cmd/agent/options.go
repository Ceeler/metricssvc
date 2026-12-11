package main

import (
	"errors"
	"flag"
	"os"
	"strconv"
	"strings"

	"github.com/Ceeler/metricssvc/internal/logger"
	"go.uber.org/zap"
)

const (
	_defaultAddress        = "localhost:8080"
	_defaultReportInterval = 10
	_defaultPollInterval   = 2
)

type options struct {
	address        string
	reportInterval int
	pollInterval   int
}

func parseOptions() (*options, error) {
	ops := &options{}
	log := logger.Get().With(zap.String("component", "options"))
	flag.StringVar(&ops.address, "a", _defaultAddress, "Address and port of server")
	flag.IntVar(&ops.reportInterval, "r", _defaultReportInterval, "Interval of sending reports, seconds")
	flag.IntVar(&ops.pollInterval, "p", _defaultPollInterval, "Interval of reading metrics, seconds")
	flag.Parse()

	if address, ok := os.LookupEnv("ADDRESS"); ok {
		logger.Get().Info("Used ENV variable ADDRESS", zap.String("ADDRESS", address))
		ops.address = address
	}

	if reportInterval, ok := os.LookupEnv("REPORT_INTERVAL"); ok {
		log.Info("Used ENV variable REPORT_INTERVAL", zap.String("REPORT_INTERVAL", reportInterval))
		i, err := strconv.ParseInt(reportInterval, 10, 32)
		if err != nil {
			return nil, errors.New("report interval value is not a number")
		}
		ops.reportInterval = int(i)
	}

	if pollInterval, ok := os.LookupEnv("POLL_INTERVAL"); ok {
		log.Info("Used ENV variable POLL_INTERVAL", zap.String("POLL_INTERVAL", pollInterval))
		i, err := strconv.ParseInt(pollInterval, 10, 32)
		if err != nil {
			return nil, errors.New("poll interval value is not a number")
		}
		ops.pollInterval = int(i)
	}

	flag.Visit(func(fl *flag.Flag) {
		log.Info("Used flag variable",
			zap.String("flag", fl.Name),
			zap.Stringer("value", fl.Value))
	})

	if ops.reportInterval <= 0 {
		return nil, errors.New("report interval too low or below zero")
	}

	if ops.pollInterval <= 0 {
		return nil, errors.New("poll interval too low or below zero")
	}

	if !strings.HasPrefix(ops.address, "http://") && !strings.HasPrefix(ops.address, "https://") {
		ops.address = "http://" + ops.address
	}

	return ops, nil
}
