package main

import (
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/repository"
	"github.com/Ceeler/metricssvc/internal/server"
	"github.com/Ceeler/metricssvc/internal/service"
	"go.uber.org/zap"
)

func main() {
	logger.Initialize("info")
	ops := parseOptions()

	repo := repository.NewMemStorage()

	backup, err := service.NewFileBackup(ops.restoreFile, repo)

	if err != nil {
		logger.Get().Error("Couldn't initialize backup service, backup store will be skipped", zap.Error(err))
	} else {
		defer backup.Close()
	}

	svc := service.NewMetric(repo, backup,
		ops.restore, time.Duration(ops.storeInterval)*time.Second)

	server.Run(ops.address, svc)
}
