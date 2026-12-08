package logger

import "go.uber.org/zap"

var _log *zap.Logger = zap.NewNop()

func Initialize(level string) error {
	lvl, err := zap.ParseAtomicLevel(level)
	if err != nil {
		return err
	}

	cfg := zap.NewProductionConfig()

	cfg.Level = lvl

	zl, err := cfg.Build()
	if err != nil {
		return err
	}

	_log = zl

	return nil
}

func Get() *zap.Logger {
	return _log
}

func GetWithFields(fields ...zap.Field) *zap.Logger {
	return _log.With(fields...)
}
