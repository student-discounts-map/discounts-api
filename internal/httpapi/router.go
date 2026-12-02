package httpapi

import (
	"log/slog"
	"net/http"
)

type statusProbe struct {
	header http.Header
	status int
}

func (p *statusProbe) Header() http.Header {
	return p.header
}

func (p *statusProbe) WriteHeader(status int) {
	p.status = status
}

func (p *statusProbe) Write(body []byte) (int, error) {
	return len(body), nil
}

func NewRouter(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(logger, w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return logRequests(logger, recoverPanics(logger, jsonRoutingErrors(logger, mux)))
}

func jsonRoutingErrors(logger *slog.Logger, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		probe := &statusProbe{header: http.Header{}}
		mux.ServeHTTP(probe, r)

		if probe.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", probe.header.Get("Allow"))
			writeError(logger, w, http.StatusMethodNotAllowed, "")
			return
		}
		writeError(logger, w, http.StatusNotFound, "")
	})
}
