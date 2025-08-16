package logger

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type ctxKeyLogger struct{}

func InitializeLogger(env, levelStr, serviceName, version string) (*zap.Logger, error) {
	// 1. Parse log level from env/flag
	level := zapcore.InfoLevel
	if err := level.UnmarshalText([]byte(levelStr)); err != nil {
		return nil, err
	}

	// 2. Base config
	cfg := zap.Config{
		Level:       zap.NewAtomicLevelAt(level),
		Development: env != "production",
		Encoding:    "json",
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "ts",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.LowercaseLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.StringDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
	}

	logDir := "./logs"

	// ensure directory exists
	os.MkdirAll(logDir, 0o755)
	lumberjackLogger := &lumberjack.Logger{
		Filename:   filepath.Join(logDir, "app.log"),
		MaxSize:    100, // megabytes
		MaxBackups: 7,
		MaxAge:     30,   // days
		Compress:   true, // disabled by default
	}

	// 4. OutputPaths
	if env == "production" {
		cfg.OutputPaths = []string{"stdout", lumberjackLogger.Filename}
		cfg.ErrorOutputPaths = []string{"stderr", lumberjackLogger.Filename}
	} else {
		cfg.OutputPaths = []string{"stdout"}
		cfg.ErrorOutputPaths = []string{"stderr"}
	}

	// 5. Build
	logger, err := cfg.Build(
		zap.AddCaller(),                       // include file:line
		zap.AddStacktrace(zapcore.ErrorLevel), // stacktrace on errors+
		zap.WrapCore(func(core zapcore.Core) zapcore.Core {
			// wrap with sampling: after 100 msgs, sample 1%
			return zapcore.NewSamplerWithOptions(core, time.Second, 100, 1)
		}),
	)
	if err != nil {
		return nil, err
	}

	// 6. Add global fields: service, version, hostname
	logger = logger.With(
		zap.String("service", serviceName),
		zap.String("version", version),
	)

	zap.ReplaceGlobals(logger) // optional, for packages that call zap.L()
	return logger, nil
}

// From your HTTP handlers or worker code:
func FromContext(ctx context.Context) *zap.Logger {
	if lg, ok := ctx.Value(ctxKeyLogger{}).(*zap.Logger); ok {
		return lg
	}
	return zap.L() // fallback to global
}

func WithLogger(ctx context.Context, lg *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKeyLogger{}, lg)
}
