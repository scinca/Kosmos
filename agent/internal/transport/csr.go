package transport

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/scinca/Kosmos/internal/identity"
)

type enrollResponse struct {
	Certificate   string `json:"certificate"`
	CACertificate string `json:"caCertificate"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func SendCSR(ctx context.Context, csr identity.PEM, token string) (identity.PEM, error) {
	requestUrl, err := url.JoinPath("http://localhost:3000", "/api/v1/devices/enroll")
	if err != nil {
		return nil, fmt.Errorf("bad url")
	}
	body, err := json.Marshal(map[string]string{"csr": string(csr)})
	if err != nil {
		return nil, err
	}

	rctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(rctx, http.MethodPost, requestUrl, bytes.NewReader(body))

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: defaultTimeout}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}

	defer res.Body.Close()

	limited := io.LimitReader(res.Body, 64<<10)

	if res.StatusCode != http.StatusCreated {
		var e errorResponse
		_ = json.UnmarshalRead(limited, &e) // best effort
		return nil, fmt.Errorf("enrollment failed: %s: %s", res.Status, e.Error)
	}

	if res.StatusCode != http.StatusOK {
		return nil, err

	}
	var out enrollResponse
	if err := json.UnmarshalRead(limited, &out); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if out.Certificate == "" {
		return nil, fmt.Errorf("response contains no certificate")
	}

	return identity.PEM(out.Certificate), nil
}
