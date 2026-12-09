package service

import (
	"context"
	"time"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/model"
	"go.uber.org/zap"
)

type MetricStore interface {
	GetAll() []*model.Metrics
	Get(metric model.MetricType, name string) *model.Metrics
	Save(*model.Metrics)
}

type BackupStore interface {
	Load() error
	Save() error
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

func (ms *Metric) GetMetric(metricType model.MetricType, name string) *model.Metrics {
	return ms.metricRepository.Get(metricType, name)
}

func (ms *Metric) UpdateCounter(name string, value int64) {
	log := logger.Get()
	metric := ms.metricRepository.Get(model.Counter, name)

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

	ms.metricRepository.Save(metric)

	if ms.synchronus {
		if err := ms.backupStore.Save(); err != nil {
			log.Error("Error saving backup", zap.Error(err))
		}
	}
}

func (ms *Metric) UpdateGauge(name string, value float64) {
	log := logger.Get()
	metric := ms.metricRepository.Get(model.Gauge, name)

	if metric == nil {
		metric = &model.Metrics{
			ID:    name,
			MType: string(model.Gauge),
		}
	}

	metric.Value = &value

	ms.metricRepository.Save(metric)

	if ms.synchronus {
		if err := ms.backupStore.Save(); err != nil {
			log.Error("Error saving backup", zap.Error(err))
		}
	}
}

func (ms *Metric) GetAllMetrics() []*model.Metrics {
	return ms.metricRepository.GetAll()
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
			if err := backupStore.Save(); err != nil {
				log.Error("Error with backup file", zap.Error(err))
			}
		}
	}
}
