package transport

import (
	"crypto/tls"
	"log/slog"
	"net/http"
	"time"

	"github.com/scinca/Kosmos/agent/internal/identity"
	"github.com/scinca/Kosmos/agent/internal/shared/logger"
)

const defaultTimeout = 10 * time.Second

var transportLogger = logger.NewModuleLogger("transport")

type ApiClient struct {
	baseUrl string
	client  *http.Client
	log     *slog.Logger
}

func New(id *identity.Identity, baseUrl string) *ApiClient {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion:           tls.VersionTLS13,
			GetClientCertificate: id.GetClientCertificate,
		},
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: defaultTimeout,
	}

	return &ApiClient{
		baseUrl: baseUrl,
		client: &http.Client{
			Transport: tr,
			Timeout:   defaultTimeout,
		},
		log: transportLogger,
	}

}
