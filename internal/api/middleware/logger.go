package middleware

import (
	"os"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func InitRequestLogger() echo.MiddlewareFunc {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	return echomw.RequestLoggerWithConfig(echomw.RequestLoggerConfig{
		LogStatus:       true,
		LogURI:          true,
		LogMethod:       true,
		LogRemoteIP:     true,
		LogResponseSize: true,
		LogLatency:      true,
		LogReferer:      true,
		LogUserAgent:    true,
		LogError:        true,

		HandleError: true,

		LogValuesFunc: func(_ echo.Context, v echomw.RequestLoggerValues) error {
			event := levelFor(v)

			event.
				Str("HostName", hostname).
				Int("Status", v.Status).
				Str("Path", v.URI).
				Str("Method", v.Method).
				Str("ClientIP", v.RemoteIP).
				Int64("Size", v.ResponseSize).
				Int64("Latency", v.Latency.Milliseconds()).
				Str("Referer", v.Referer).
				Str("UserAgent", v.UserAgent)

			if v.Error != nil {
				event.Str("Errors", v.Error.Error())
			}

			event.Msg("request")
			return nil
		},
	})
}

func levelFor(v echomw.RequestLoggerValues) *zerolog.Event {
	switch {
	case v.Error != nil, v.Status >= 500:
		return log.Error()
	case v.Status >= 400:
		return log.Warn()
	default:
		return log.Info()
	}
}
