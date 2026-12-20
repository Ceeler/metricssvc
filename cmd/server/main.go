package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/repository"
	"github.com/Ceeler/metricssvc/internal/server"
	"github.com/Ceeler/metricssvc/internal/service"
	"github.com/Ceeler/metricssvc/migrations"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"go.uber.org/zap"
)

func main() {
	if err := logger.Initialize("info"); err != nil {
		panic(err)
	}

	log := logger.Get()
	ops := parseOptions()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var repo service.MetricStore
	var backup service.BackupStore
	var db *sql.DB
	if len(ops.databaseDSN) > 0 {
		var err error
		db, err = sql.Open("pgx", ops.databaseDSN)
		if err != nil {
			log.Panic("Couldn't connect to DB")
		}
		if err := startMigration(db); err != nil {
			log.Error("Error with migration", zap.Error(err))
		}
		repo = repository.NewDB(db)
	} else {
		repo = repository.NewMemStorage()

		if len(ops.restoreFile) > 0 {
			fb, err := service.NewFileBackup(ctx, ops.restoreFile, repo, ops.restore)
			if err != nil {
				log.Error("Couldn't initialize backup service, backup store will be skipped", zap.Error(err))
			} else {
				backup = fb
			}
		}
	}

	svc := service.NewMetric(ctx, repo, backup, time.Duration(ops.storeInterval)*time.Second)

	server.Run(ops.address, db, svc)
}

func startMigration(db *sql.DB) error {
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source,
		"postgres", driver)

	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}
