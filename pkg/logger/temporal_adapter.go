package logger

import (
	temporallog "go.temporal.io/sdk/log"
)

// TemporalAdapter wraps our Logger to satisfy go.temporal.io/sdk/log.Logger,
// routing all Temporal SDK internal logs through our structured slog logger.
type TemporalAdapter struct {
	log Logger
}

// NewTemporalAdapter returns a Temporal-compatible logger backed by our Logger.
func NewTemporalAdapter(log Logger) temporallog.Logger {
	return &TemporalAdapter{log: log}
}

func (a *TemporalAdapter) Debug(msg string, keyvals ...interface{}) {
	a.log.Debug(msg, keyvals...)
}

func (a *TemporalAdapter) Info(msg string, keyvals ...interface{}) {
	a.log.Info(msg, keyvals...)
}

func (a *TemporalAdapter) Warn(msg string, keyvals ...interface{}) {
	a.log.Warn(msg, keyvals...)
}

func (a *TemporalAdapter) Error(msg string, keyvals ...interface{}) {
	a.log.Error(msg, keyvals...)
}
