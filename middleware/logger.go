package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

type Config struct {
	EnableLogging bool
	ColorLogging  bool
}

// responseWriter is a custom wrapper to capture the HTTP status code
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware wraps an http.Handler to log request details
func LoggingMiddleware(next http.Handler, config Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !config.EnableLogging {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()

		// Wrap ResponseWriter to capture the status code
		wrappedWriter := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrappedWriter, r)

		duration := time.Since(start)
		status := wrappedWriter.status
		method := r.Method
		path := r.URL.Path

		if config.ColorLogging {
			log.Print(formatColouredLog(method, path, status, duration))
		} else {
			log.Printf("%s %s %d %v", method, path, status, duration)
		}
	})
}

func formatColouredLog(method, path string, status int, duration time.Duration) string {
	// ANSI Color Codes
	const (
		Reset  = "\033[0m"
		Red    = "\033[31m"
		Green  = "\033[32m"
		Yellow = "\033[33m"
		Blue   = "\033[34m"
		Cyan   = "\033[36m"
	)

	// Colorize Method
	methodColor := Reset
	switch method {
	case "GET":
		methodColor = Blue
	case "POST":
		methodColor = Cyan
	}

	// Colorize Status
	statusColor := Reset
	switch {
	case status >= 200 && status < 300:
		statusColor = Green
	case status >= 300 && status < 400:
		statusColor = Yellow
	case status >= 400:
		statusColor = Red
	}

	return fmt.Sprintf("%s%s%s %s %s%d%s %v",
		methodColor, method, Reset,
		path,
		statusColor, status, Reset,
		duration,
	)
}
