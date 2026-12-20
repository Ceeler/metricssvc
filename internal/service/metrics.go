package service

import (
	"context"
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/model"
	"go.uber.org/zap"
)

type MetricStore interface {
	GetAll(ctx context.Context) ([]*model.Metrics, error)
	Get(ctx context.Context, metric model.MetricType, name string) (*model.Metrics, error)
	Save(ctx context.Context, metric *model.Metrics) error
}

type BackupStore interface {
	Load(ctx context.Context) error
	Save(ctx context.Context) error
}

type Metric struct {
	metricRepository MetricStore
	backupStore      BackupStore
	synchronus       bool
}

func NewMetric(ctx context.Context, repo MetricStore, backupStore BackupStore, storeInterval time.Duration) *Metric {
	m := &Metric{
		metricRepository: repo,
		backupStore:      backupStore,
	}

	if backupStore != nil {
		if storeInterval == 0 {
			m.synchronus = true
		} else {
			go saveBackup(ctx, backupStore, storeInterval)
		}
	}

	return m
}

func (ms *Metric) GetMetric(ctx context.Context, metricType model.MetricType, name string) (*model.Metrics, error) {
	return ms.metricRepository.Get(ctx, metricType, name)
}

func (ms *Metric) UpdateCounter(ctx context.Context, name string, value int64) error {
	log := logger.Get()
	metric, err := ms.metricRepository.Get(ctx, model.Counter, name)
	if err != nil {
		return err
	}

	if metric == nil {
		metric = &model.Metrics{
			ID:    name,
			MType: string(model.Counter),
		}
	}

	if metric.Delta == nil {
		metric.Delta = new(int64)
	}

	*metric.Delta = *metric.Delta + value

	if err := ms.metricRepository.Save(ctx, metric); err != nil {
		return err
	}

	if ms.synchronus {
		if err := ms.backupStore.Save(ctx); err != nil {
			log.Error("Error saving backup", zap.Error(err))
		}
	}
	return nil
}

func (ms *Metric) UpdateGauge(ctx context.Context, name string, value float64) error {
	log := logger.Get()
	metric, err := ms.metricRepository.Get(ctx, model.Gauge, name)

	if err != nil {
		return err
	}

	if metric == nil {
		metric = &model.Metrics{
			ID:    name,
			MType: string(model.Gauge),
		}
	}

	metric.Value = &value

	if err := ms.metricRepository.Save(ctx, metric); err != nil {
		return err
	}

	if ms.synchronus {
		if err := ms.backupStore.Save(ctx); err != nil {
			log.Error("Error saving backup", zap.Error(err))
		}
	}
	return nil
}

func (ms *Metric) GetAllMetrics(ctx context.Context) ([]*model.Metrics, error) {
	return ms.metricRepository.GetAll(ctx)
}

func saveBackup(ctx context.Context, backupStore BackupStore, storeInterval time.Duration) {
	log := logger.Get()
	ticker := time.NewTicker(storeInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := backupStore.Save(ctx); err != nil {
				log.Error("Error with backup file", zap.Error(err))
			}
		}
	}
}
