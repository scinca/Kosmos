package main

import (
	"log/slog"

	"github.com/scinca/Kosmos/server/internal/logger"
)

type Server struct {
	log *slog.Logger
}

func new() *Server {
	return &Server{
		log: logger.NewModuleLogger("server"),
	}
}
