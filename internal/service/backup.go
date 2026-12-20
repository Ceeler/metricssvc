package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/Ceeler/metricssvc/internal/logger"
	"github.com/Ceeler/metricssvc/internal/model"
	"go.uber.org/zap"
)

const _defaultName = "metrics.json"

type FileBackup struct {
	metricStore MetricStore
	path        string
}

var _ BackupStore = (*FileBackup)(nil)

func NewFileBackup(ctx context.Context, path string, metricStore MetricStore, restore bool) (*FileBackup, error) {
	if len(path) == 0 {
		path = _defaultName
	}

	fb := &FileBackup{
		path:        path,
		metricStore: metricStore,
	}

	if restore {
		if err := fb.Load(ctx); err != nil {
			return nil, err
		}
	}

	return fb, nil
}

// Load implements [BackupStore].
func (f *FileBackup) Load(ctx context.Context) error {
	log := logger.Get()
	if err := ctx.Err(); err != nil {
		return err
	}
	file, err := os.Open(f.path)
	if err != nil {
		//File not exist nothing to load, not error
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer file.Close()

	var dtos []*model.MetricsDto

	jd := json.NewDecoder(file)
	if err := jd.Decode(&dtos); err != nil {
		//Empty file nothing to load, not error
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}

	for _, v := range dtos {
		err := f.metricStore.Save(ctx, &model.Metrics{
			ID:    v.ID,
			MType: v.MType,
			Delta: v.Delta,
			Value: v.Value,
		})
		if err != nil {
			log.Error("Error with restoring metric from file", zap.Error(err), zap.String("metric_id", v.ID))
		}
	}

	return nil
}

// Save implements [BackupStore].
func (f *FileBackup) Save(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	metrics, err := f.metricStore.GetAll(ctx)
	if err != nil {
		return err
	}

	dtos := mapToDto(metrics)

	file, err := os.CreateTemp(filepath.Dir(f.path), "backup-*.json")
	if err != nil {
		return err
	}
	defer file.Close()

	jw := json.NewEncoder(file)
	if err := jw.Encode(&dtos); err != nil {
		return err
	}

	if err := os.Rename(file.Name(), f.path); err != nil {
		return err
	}

	return nil
}

func mapToDto(metrics []*model.Metrics) []*model.MetricsDto {
	dtos := make([]*model.MetricsDto, 0, len(metrics))
	for _, v := range metrics {
		dtos = append(dtos, &model.MetricsDto{
			ID:    v.ID,
			MType: v.MType,
			Value: v.Value,
			Delta: v.Delta,
		})
	}

	return dtos
}
