package repository

import (
	"context"

	"github.com/Ceeler/metricssvc/internal/model"
	"github.com/Ceeler/metricssvc/internal/service"
)

type MemStorage struct {
	metricsMap map[model.MetricType]map[string]*model.Metrics
}

func NewMemStorage() *MemStorage {
	metricsMap := make(map[model.MetricType]map[string]*model.Metrics)
	return &MemStorage{
		metricsMap: metricsMap,
	}
}

var _ service.MetricStore = (*MemStorage)(nil)

// Получаем указатель, и кладем в мапу копию
func (m *MemStorage) Save(ctx context.Context, metric *model.Metrics) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	metricType := model.MetricType(metric.MType)

	metrics, ok := m.metricsMap[metricType]
	if !ok {
		metrics = make(map[string]*model.Metrics)
		m.metricsMap[metricType] = metrics
	}

	metrics[metric.ID] = deepClone(metric)

	return nil
}

// Возвращает ссылку на копию нужного элемента, или nil если элемент не найден
func (m *MemStorage) Get(ctx context.Context, metric model.MetricType, name string) (*model.Metrics, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	metrics, ok := m.metricsMap[metric]
	if ok {
		return deepClone(metrics[name]), nil
	}

	return nil, nil
}

// Возвращает ссылки на копии элеметов из хранилища
func (m *MemStorage) GetAll(ctx context.Context) ([]*model.Metrics, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	all := make([]*model.Metrics, 0)
	for _, metrics := range m.metricsMap {
		for _, metric := range metrics {
			all = append(all, deepClone(metric))
		}
	}

	return all, nil
}

func deepClone(original *model.Metrics) *model.Metrics {
	if original == nil {
		return nil
	}
	copy := *original
	if original.Delta != nil {
		d := *original.Delta
		copy.Delta = &d
	}
	if original.Value != nil {
		v := *original.Value
		copy.Value = &v
	}
	return &copy
}
