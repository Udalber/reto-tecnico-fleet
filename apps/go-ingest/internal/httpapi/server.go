package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/anudr/reto_tecnico/apps/go-ingest/internal/config"
)

func NewServer(cfg config.Config, prod producer, log *slog.Logger) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	tel := &TelemetryHandler{
		Produce:      prod,
		MaxBodyBytes: cfg.MaxBodyBytes,
		Log:          log,
	}
	rl := newTokenRateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst)
	var h http.Handler = tel
	h = rl.middleware(h)
	h = requireAuth(cfg.IngestToken)(h)
	mux.Handle("POST /v1/telemetry", h)

	var handler http.Handler = mux
	handler = securityHeaders(handler)

	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		// MaxHeaderBytes keeps abuse surface small (body limited separately).
		MaxHeaderBytes: 8 << 10,
		ErrorLog:       slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
}
