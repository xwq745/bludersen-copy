package logging

import (
	"io"
	stdlog "log"
	"os"
	"strings"
	"time"

	"github.com/mishakrpv/blundersen/pkg/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

func init() {
	// hide the first logs before the setup of the logger.
	zerolog.SetGlobalLevel(zerolog.ErrorLevel)
}

func SetupLogger(logConfig *config.Log) error {
	w := logWriter(logConfig)

	logLevel := logLevel(logConfig)
	zerolog.SetGlobalLevel(logLevel)

	logCtx := zerolog.New(w).With().Timestamp()
	if logLevel <= zerolog.DebugLevel {
		logCtx = logCtx.Caller()
	}

	log.Logger = logCtx.Logger().Level(logLevel)

	zerolog.DefaultContextLogger = &log.Logger

	stdlog.SetFlags(stdlog.Lshortfile | stdlog.LstdFlags)
	stdlog.SetOutput(noLevel(log.Logger, zerolog.DebugLevel))

	return nil
}

func logWriter(logConfig *config.Log) io.Writer {
	var w io.Writer = os.Stdout

	if logConfig != nil && len(logConfig.FilePath) > 0 {
		_, _ = os.OpenFile(logConfig.FilePath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o666)
		w = &lumberjack.Logger{
			Filename:   logConfig.FilePath,
			MaxSize:    logConfig.MaxSize,
			MaxBackups: logConfig.MaxBackups,
			MaxAge:     logConfig.MaxAge,
			Compress:   logConfig.Compress,
		}
	}

	if logConfig == nil || logConfig.Format != "json" {
		w = zerolog.ConsoleWriter{
			Out:        w,
			TimeFormat: time.RFC3339,
			NoColor:    logConfig != nil && (logConfig.NoColor || len(logConfig.FilePath) > 0),
		}
	}

	return w
}

func logLevel(logConfig *config.Log) zerolog.Level {
	levelStr := "error"
	if logConfig != nil && logConfig.Level != "" {
		levelStr = strings.ToLower(logConfig.Level)
	}

	logLevel, err := zerolog.ParseLevel(strings.ToLower(levelStr))
	if err != nil {
		log.Error().Err(err).
			Str("logLevel", levelStr).
			Msg("Unspecified or invalid log level, setting the level to default (ERROR)...")

		logLevel = zerolog.ErrorLevel
	}

	return logLevel
}

func noLevel(logger zerolog.Logger, level zerolog.Level) zerolog.Logger {
	return logger.Hook(newNoLevelHook(logger.GetLevel(), level))
}

type noLevelHook struct {
	minLevel zerolog.Level
	level    zerolog.Level
}

func newNoLevelHook(minLevel zerolog.Level, level zerolog.Level) *noLevelHook {
	return &noLevelHook{minLevel: minLevel, level: level}
}

func (n noLevelHook) Run(e *zerolog.Event, level zerolog.Level, _ string) {
	if n.minLevel > n.level {
		e.Discard()
		return
	}

	if level == zerolog.NoLevel {
		e.Str("level", n.level.String())
	}
}
