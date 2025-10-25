package logger

import (
	"log/slog"
	"os"
	"time"
)

// Init initializes the global slog logger with a JSON handler and the given level.
func Init(level slog.Level) *slog.Logger {
	var handler slog.Handler
	var lv slog.LevelVar
	lv.Set(level)
	options := slog.HandlerOptions{
		Level: &lv,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// time属性をカスタマイズ
			if a.Key == slog.TimeKey {
				loc, _ := time.LoadLocation("Asia/Tokyo")
				t := a.Value.Time().In(loc)
				// 好きなフォーマットに変更（例：RFC3339ではなく日付＋時刻）
				a.Value = slog.StringValue(t.Format("2006-01-02 15:04:05"))
			}
			return a
		},
	}
	if isLocalOrTest(os.Getenv("ENV")) {
		handler = slog.NewTextHandler(os.Stdout, &options)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &options)
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger
}

func isLocalOrTest(env string) bool {
	return (env == "local" || env == "test")
}

// InitFromEnv initializes slog using the LOG_LEVEL environment variable.
// Supported values (case-insensitive): debug, info, warn, error. Defaults to info.
// func InitFromEnv() {
// 	lvl := os.Getenv("LOG_LEVEL")
// 	l := slog.LevelInfo
// 	switch strings.ToLower(lvl) {
// 	case "debug":
// 		l = slog.LevelDebug
// 	case "info":
// 		l = slog.LevelInfo
// 	case "warn", "warning":
// 		l = slog.LevelWarn
// 	case "error":
// 		l = slog.LevelError
// 	case "":
// 		// default to info
// 		l = slog.LevelInfo
// 	default:
// 		// unknown value -> info
// 		l = slog.LevelInfo
// 	}
// 	Init(l)
// }
