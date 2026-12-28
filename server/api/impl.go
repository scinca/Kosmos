package api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/scinca/Kosmos/server/internal/logger"
)

type Server struct {
	Log *slog.Logger
}

var _ StrictServerInterface = (*Server)(nil)

func (s *Server) EnrollCertificate(ctx context.Context, request EnrollCertificateRequestObject) (EnrollCertificateResponseObject, error) {
	return EnrollCertificate200ApplicationpkixCertResponse{}, errors.New("not implemented")
}

func (s *Server) RefreshCertificate(ctx context.Context, request RefreshCertificateRequestObject) (RefreshCertificateResponseObject, error) {
	return RefreshCertificate200ApplicationpkixCertResponse{}, errors.New("not implemented")
}

func NewServer() *Server {
	return &Server{
		Log: logger.NewModuleLogger("server"),
	}
}
