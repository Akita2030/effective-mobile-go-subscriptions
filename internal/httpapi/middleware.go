package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.status = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			startedAt := time.Now()
			wrapped := &responseWriter{
				ResponseWriter: writer,
				status:         http.StatusOK,
			}

			next.ServeHTTP(wrapped, request)

			logger.Info(
				"http request completed",
				slog.String("method", request.Method),
				slog.String("path", request.URL.Path),
				slog.Int("status", wrapped.status),
				slog.Duration("duration", time.Since(startedAt)),
				slog.String("request_id", middleware.GetReqID(request.Context())),
			)
		})
	}
}
