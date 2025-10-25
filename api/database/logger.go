package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	glogger "gorm.io/gorm/logger"
	"gorm.io/gorm/utils"
)

type Config = glogger.Config

// New initialize logger
func New(config Config) glogger.Interface {
	return &logger{
		Config: config,
	}
}

type logger struct {
	Config
}

func (l *logger) LogMode(level glogger.LogLevel) glogger.Interface {
	newlogger := *l
	newlogger.LogLevel = level
	return &newlogger
}

// Info print info
func (l *logger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= glogger.Info {
		slog.Info(fmt.Sprintf(msg, data...), "file", utils.FileWithLineNum())
	}
}

// Warn print warn messages
func (l *logger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= glogger.Warn {
		slog.Warn(fmt.Sprintf(msg, data...), "file", utils.FileWithLineNum())
	}
}

// Error print error messages
func (l *logger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.LogLevel >= glogger.Error {
		slog.Error(fmt.Sprintf(msg, data...), "file", utils.FileWithLineNum())
	}
}

// Trace print sql message
func (l *logger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.LogLevel <= glogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	isSlow := elapsed > l.SlowThreshold && l.SlowThreshold != 0
	sql, rows := fc()
	if rows == -1 {
		rows = 0
	}

	switch {
	case err != nil && l.LogLevel >= glogger.Error && (!errors.Is(err, glogger.ErrRecordNotFound) || !l.IgnoreRecordNotFoundError):
		slog.Error("SQL Log", "err", err, "sql", sql, "file", utils.FileWithLineNum(), "sql_latency", elapsedTime(elapsed), "rows", rows)
	case isSlow && l.LogLevel >= glogger.Warn:
		slog.Warn("SQL Log", "slow_threshold", l.SlowThreshold, "sql", sql, "file", utils.FileWithLineNum(), "sql_latency", elapsedTime(elapsed), "rows", rows)
	case l.LogLevel == glogger.Info:
		slog.Info("SQL Log", "sql", sql, "file", utils.FileWithLineNum(), "sql_latency", elapsedTime(elapsed), "rows", rows)
	}
}

func elapsedTime(t time.Duration) string {
	return fmt.Sprintf("%.3fms", float64(t.Nanoseconds())/1e6)
}
