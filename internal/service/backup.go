package service

import (
	"encoding/json"
	"io"
	"os"

	"github.com/Ceeler/metricssvc/internal/model"
)

const _defaultName = "metrics.json"

type FileBackup struct {
	metricStore MetricStore
	backup      *os.File
}

var _ BackupStore = (*FileBackup)(nil)

func NewFileBackup(path string, metricStore MetricStore) (*FileBackup, error) {
	if len(path) == 0 {
		path = _defaultName
	}
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}

	return &FileBackup{
		backup:      file,
		metricStore: metricStore,
	}, nil
}

// Load implements [BackupStore].
func (f *FileBackup) Load() error {
	var dtos []*model.MetricsDto

	jd := json.NewDecoder(f.backup)
	if err := jd.Decode(&dtos); err != nil {
		//Empty file nothing to save, not error
		if err == io.EOF {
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

	if _, err := f.backup.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := f.backup.Truncate(0); err != nil {
		return err
	}
	jw := json.NewEncoder(f.backup)
	if err := jw.Encode(&dtos); err != nil {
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

func (f *FileBackup) Close() error {
	return f.backup.Close()
}
