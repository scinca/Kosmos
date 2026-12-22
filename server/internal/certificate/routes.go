package certificate

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/scinca/Kosmos/server/internal/logger"
)

type server struct {
	certService ICertificateService
	log         *slog.Logger
}

func RegisterEndpoints(e *echo.Echo) {
	server := &server{
		log: logger.NewModuleLogger("certificate"),
	}
	group := e.Group("/certificate")

	group.POST("/enroll", server.enroll)
	// refresh
}

type ICertificateService interface {
	SignCsr(ctx context.Context, csrDER []byte, deviceId uuid.UUID) ([]byte, error)
	// Refresh
}

// c.Request().Context()
func (s *server) enroll(c *echo.Context) error {
	token := c.Request().Header.Get(echo.HeaderAuthorization)
	if token == "" {
		return echo.ErrUnauthorized
	}
	return c.String(200, token)
}
