package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/VictoriaMetrics/metrics"
)

type responseWriter struct {
	http.ResponseWriter
	code int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	if rw.code != 0 {
		return
	}
	if statusCode >= 200 || statusCode == http.StatusSwitchingProtocols {
		rw.code = statusCode
	}
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(data []byte) (int, error) {
	if rw.code == 0 {
		rw.code = http.StatusOK
	}
	return rw.ResponseWriter.Write(data)
}

func WithMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &responseWriter{ResponseWriter: w}

		startTime := time.Now()
		next.ServeHTTP(rw, r)
		if rw.code == 0 {
			rw.code = http.StatusOK
		}

		metrics.GetOrCreateHistogram(
			fmt.Sprintf(`http_request_duration_seconds{url=%q,status="%d"}`, r.URL.Path, rw.code),
		).UpdateDuration(startTime)
	})
}
