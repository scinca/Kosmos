package transport

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func SendCSR(ctx context.Context, csr []byte, token string) ([]byte, error) {
	requestUrl, err := url.JoinPath("http://localhost:3000", "/api/v1/devices/enroll")
	if err != nil {
		return nil, fmt.Errorf("bad url")
	}

	requestCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, requestUrl, bytes.NewReader(csr))
	if err != nil {
		return nil, fmt.Errorf("failed to create request object: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/pkcs10")
	req.Header.Set("Accept", "application/pkix-cert")

	client := &http.Client{Timeout: defaultTimeout}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}

	defer res.Body.Close()

	limited := io.LimitReader(res.Body, 64<<10)

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("enrollment failed status code: %s: ", res.Status)
	}

	if res.StatusCode != http.StatusOK {
		return nil, err

	}

	certDER, err := io.ReadAll(limited)
	if err != nil || certDER == nil {
		return nil, fmt.Errorf("failed to read enrollment certificate: %w", err)
	}

	return certDER, nil
}
