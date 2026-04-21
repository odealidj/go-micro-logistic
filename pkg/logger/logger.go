package logger

import (
	"go.uber.org/zap"
)

var Log *zap.Logger

func InitLogger() {
	Log, _ = zap.NewProduction()
}

func WithTrace(traceID string) *zap.Logger {
	if traceID == "" {
		return Log
	}
	return Log.With(zap.String("trace_id", traceID))
}
