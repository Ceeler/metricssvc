package main

import (
	"context"
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/repository"
	"github.com/Ceeler/metricssvc/internal/server"
	"github.com/Ceeler/metricssvc/internal/service"
	"go.uber.org/zap"
)

func main() {
	if err := logger.Initialize("info"); err != nil {
		panic(err)
	}
	log := logger.Get()
	ops := parseOptions()

	repo := repository.NewMemStorage()

	backup, err := service.NewFileBackup(ops.restoreFile, repo, ops.restore)

	if err != nil {
		log.Error("Couldn't initialize backup service, backup store will be skipped", zap.Error(err))
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := service.NewMetric(ctx, repo, backup, time.Duration(ops.storeInterval)*time.Second)

	server.Run(ops.address, svc)
}
