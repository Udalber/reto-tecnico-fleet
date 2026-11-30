package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/anudr/reto_tecnico/apps/montecarlo/internal/sim"
)

// HTTPPublisher posts telemetry.event.v1 to Go ingest (modo A).
type HTTPPublisher struct {
	Client  *http.Client
	BaseURL string
	Token   string
}

func NewHTTPPublisher(baseURL, token string) *HTTPPublisher {
	return &HTTPPublisher{
		Client: &http.Client{
			Timeout: 8 * time.Second,
		},
		BaseURL: stringsTrimRightSlash(baseURL),
		Token:   token,
	}
}

func (p *HTTPPublisher) Publish(ctx context.Context, ev sim.Event) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	url := p.BaseURL + "/v1/telemetry"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.Token != "" {
		req.Header.Set("Authorization", "Bearer "+p.Token)
	}

	res, err := p.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))

	if res.StatusCode != http.StatusAccepted && res.StatusCode != http.StatusOK {
		return fmt.Errorf("ingest HTTP %d", res.StatusCode)
	}
	return nil
}

func stringsTrimRightSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
