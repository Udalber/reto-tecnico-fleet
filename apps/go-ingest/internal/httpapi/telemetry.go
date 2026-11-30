package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/anudr/reto_tecnico/apps/go-ingest/internal/domain"
)

type producer interface {
	ProduceBoth(ctx context.Context, busID string, payload []byte) error
}

type TelemetryHandler struct {
	Produce      producer
	MaxBodyBytes int64
	Log          *slog.Logger
}

func (h *TelemetryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}

	ct := r.Header.Get("Content-Type")
	if ct != "" && !strings.HasPrefix(strings.ToLower(ct), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "content-type must be application/json", "unsupported_media_type")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.MaxBodyBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload too large", "payload_too_large")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid body", "invalid_body")
		return
	}

	var ev domain.TelemetryEvent
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&ev); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json", "invalid_json")
		return
	}
	if err := ev.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), "validation_error")
		return
	}

	// Fan-out the original validated JSON body (SPEC-20-02: same payload both topics).
	if err := h.Produce.ProduceBoth(r.Context(), ev.BusID, raw); err != nil {
		h.Log.Error("kafka fan-out failed",
			"bus_id", ev.BusID,
			"idem_key", ev.IdemKey,
			"source", ev.Source,
			"err", err,
		)
		writeError(w, http.StatusServiceUnavailable, "kafka unavailable", "kafka_unavailable")
		return
	}

	h.Log.Info("telemetry accepted",
		"bus_id", ev.BusID,
		"idem_key", ev.IdemKey,
		"source", ev.Source,
		"status", 202,
	)
	w.WriteHeader(http.StatusAccepted)
}
