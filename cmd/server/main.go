package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/repository"
	"github.com/Ceeler/metricssvc/internal/server"
	"github.com/Ceeler/metricssvc/internal/service"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

func main() {
	if err := logger.Initialize("info"); err != nil {
		panic(err)
	}
	log := logger.Get()
	ops := parseOptions()
	db, err := sql.Open("pgx", ops.databaseDSN)
	if err != nil {
		log.Panic("Couldn't connect to DB")
	}

	repo := repository.NewMemStorage()

	backup, err := service.NewFileBackup(ops.restoreFile, repo, ops.restore)

	if err != nil {
		log.Error("Couldn't initialize backup service, backup store will be skipped", zap.Error(err))
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := service.NewMetric(ctx, repo, backup, time.Duration(ops.storeInterval)*time.Second)

	server.Run(ops.address, db, svc)
}
