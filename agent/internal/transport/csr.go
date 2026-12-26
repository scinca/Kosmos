package transport

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

func SendCSR(ctx context.Context, baseURL string, csr []byte, token string) ([]byte, error) {
	requestCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	httpClient := &http.Client{Timeout: defaultTimeout}
	client, err := NewClient(baseURL, WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create enrollment client: %w", err)
	}

	res, err := client.EnrollCertificateWithBody(
		requestCtx,
		"application/pkcs10",
		bytes.NewReader(csr),
		func(_ context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Accept", "application/pkix-cert")
			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}

	defer func() {
		if err := res.Body.Close(); err != nil {
			transportLogger.Error("failed to close response body")
		}
	}()

	limited := io.LimitReader(res.Body, 64<<10)

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("enrollment failed with status %s", res.Status)
	}

	certDER, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("failed to read enrollment certificate: %w", err)
	}
	if len(certDER) == 0 {
		return nil, fmt.Errorf("enrollment response contained an empty certificate")
	}

	return certDER, nil
}
