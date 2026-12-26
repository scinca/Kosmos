package transport

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/scinca/Kosmos/agent/internal/identity"
	"github.com/scinca/Kosmos/agent/internal/logger"
)

const defaultTimeout = 10 * time.Second

var transportLogger = logger.NewModuleLogger("transport")

type ApiClient struct {
	client *ClientWithResponses
	log    *slog.Logger
}

func New(id *identity.Identity, baseUrl string) (*ApiClient, error) {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion:           tls.VersionTLS13,
			GetClientCertificate: id.GetClientCertificate,
		},
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: defaultTimeout,
	}

	client := &http.Client{
		Transport: tr,
		Timeout:   defaultTimeout,
	}

	generatedClient, err := NewClientWithResponses(baseUrl, WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("error creating client: %w", err)
	}

	return &ApiClient{
		client: generatedClient,
		log:    transportLogger,
	}, nil
}
