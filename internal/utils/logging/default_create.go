package logging

import (
	"io"
	"log"
	"strings"
	"update-test_server-db/internal/utils/config"
)

func NewDefaultLogger(cfg config.Configuration, output io.Writer) Logger {
	var level LogLevel = Debug

	if configLevelString, found := cfg.GetString("logging:level"); found {
		level = LogLevelFromString(configLevelString)
	}

	flags := log.Lmsgprefix | log.Ldate | log.Ltime

	return &DefaultLogger{
		minLevel: level,
		loggers: map[LogLevel]*log.Logger{
			Trace:       log.New(output, "TRACE ", flags),
			Debug:       log.New(output, "DEBUG ", flags),
			Information: log.New(output, "INFO ", flags),
			Warning:     log.New(output, "WARN ", flags),
			Fatal:       log.New(output, "FATAL ", flags),
		},
	}
}

func LogLevelFromString(val string) (level LogLevel) {
	switch strings.ToLower(val) {
	case "debug":
		level = Debug
	case "information":
		level = Information
	case "warning":
		level = Warning
	case "fatal":
		level = Fatal
	case "none":
		level = None
	default:
		level = Debug
	}

	return
}
