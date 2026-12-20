package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Ceeler/metricssvc/internal/model"
	"github.com/Ceeler/metricssvc/internal/service"
)

type DBStorage struct {
	db *sql.DB
}

func NewDB(db *sql.DB) *DBStorage {
	return &DBStorage{
		db: db,
	}
}

var _ service.MetricStore = (*DBStorage)(nil)

// Get implements [service.MetricStore].
func (d *DBStorage) Get(ctx context.Context, metric model.MetricType, name string) (*model.Metrics, error) {
	row := d.db.QueryRowContext(ctx, `SELECT m.id, m.type, m.value, m.delta
	                                      FROM metrics.metrics m
	                                      WHERE m.id = $1 AND m.type = $2`,
		name, metric)

	m := &model.Metrics{}

	if err := row.Scan(&m.ID, &m.MType, &m.Value, &m.Delta); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return m, nil
}

// GetAll implements [service.MetricStore].
func (d *DBStorage) GetAll(ctx context.Context) ([]*model.Metrics, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT m.id, m.type, m.value, m.delta FROM metrics.metrics m`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*model.Metrics
	for rows.Next() {
		var m model.Metrics
		if err := rows.Scan(&m.ID, &m.MType, &m.Value, &m.Delta); err != nil {
			return nil, err
		}
		metrics = append(metrics, &m)
	}

	// необходимо проверить ошибки уровня курсора
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return metrics, nil
}

// Save implements [service.MetricStore].
func (d *DBStorage) Save(ctx context.Context, model *model.Metrics) error {
	result, err := d.db.ExecContext(ctx, `INSERT INTO metrics.metrics(id, type, value, delta)
	                      VALUES ($1, $2, $3, $4)
	                      ON CONFLICT (id, type) DO UPDATE
	                      SET value = EXCLUDED.value,
	                          delta = EXCLUDED.delta`, model.ID, model.MType, model.Value, model.Delta)
	if err != nil {
		return err
	}

	if r, err := result.RowsAffected(); err != nil || r != 1 {
		return errors.New("no rows was affected")
	}

	return nil
}
