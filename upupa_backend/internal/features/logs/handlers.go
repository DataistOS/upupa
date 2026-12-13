// upupa_backend/internal/features/logs/handlers.go
package logs

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"upupa_backend/pkg/models"
)

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusResponseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *statusResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

type LogRepository interface {
	SaveLog(method, url string, status int, ip, referer string, createdAt time.Time) error
	GetLogs(limit int) ([]models.RequestLog, error)
}

func RequestLoggerMiddleware(logRepo LogRepository, fileLogger ...*FileLogger) func(http.Handler) http.Handler {
	var fLogger *FileLogger
	if len(fileLogger) > 0 {
		fLogger = fileLogger[0]
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startTime := time.Now()

			wrappedWriter := &statusResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(wrappedWriter, r)

			ip := r.RemoteAddr
			if forwardedIP := r.Header.Get("X-Forwarded-For"); forwardedIP != "" {
				ip = forwardedIP
			}

			referer := r.Header.Get("Referer")
			if referer == "" {
				referer = "N/A"
			}

			go func(method, url, ip, referer string, status int, createdAt time.Time) {
				if logRepo != nil {
					if err := logRepo.SaveLog(method, url, status, ip, referer, createdAt); err != nil {
						log.Printf("Error saving request log: %v", err)
					}
				}

				if fLogger != nil {
					if err := fLogger.WriteRequestLog(method, url, status, ip, referer, createdAt); err != nil {
						log.Printf("Error writing request log to file: %v", err)
					}
				}
			}(r.Method, r.URL.String(), ip, referer, wrappedWriter.statusCode, startTime)
		})
	}
}

func GetLogsHandler(logRepo LogRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		logsList, err := logRepo.GetLogs(100)
		if err != nil {
			http.Error(w, `{"error": "Failed to fetch logs"}`, http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(logsList)
	}
}
