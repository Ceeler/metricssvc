package service

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/Ceeler/metricssvc/internal/model"
)

const _defaultName = "metrics.json"

type FileBackup struct {
	metricStore MetricStore
	path        string
}

var _ BackupStore = (*FileBackup)(nil)

func NewFileBackup(path string, metricStore MetricStore, restore bool) (*FileBackup, error) {
	if len(path) == 0 {
		path = _defaultName
	}

	fb := &FileBackup{
		path:        path,
		metricStore: metricStore,
	}

	if restore {
		if err := fb.Load(); err != nil {
			return nil, err
		}
	}

	return fb, nil
}

// Load implements [BackupStore].
func (f *FileBackup) Load() error {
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
		f.metricStore.Save(&model.Metrics{
			ID:    v.ID,
			MType: v.MType,
			Delta: v.Delta,
			Value: v.Value,
		})
	}

	return nil
}

// Save implements [BackupStore].
func (f *FileBackup) Save() error {
	metrics := f.metricStore.GetAll()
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
