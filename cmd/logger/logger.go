package logger

import (
	"bytes"
	"io"
	"os"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func Init() {
	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	Log = zerolog.New(output).With().Timestamp().Caller().Logger()
	Log.Level(zerolog.InfoLevel)
}

func GetLogger() *zerolog.Logger {
	return &Log
}

func RequestBodyLogger(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if c.Request().Body != nil {
			bodyBytes, err := io.ReadAll(c.Request().Body)
			if err != nil {
				Log.Error().Err(err).Msg("failed to read requests body")
			} else if len(bodyBytes) > 0 {
				Log.Info().
					Str("method", c.Request().Method).
					Str("uri", c.Request().URL.RequestURI()).
					Str("body", string(bodyBytes)).
					Msg("requests with body")
				c.Request().Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}
		}
		return next(c)
	}
}
