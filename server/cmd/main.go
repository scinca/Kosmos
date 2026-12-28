package main

import (
	"net/http"
	"time"

	"github.com/scinca/Kosmos/server/api"
)

func main() {
	server := api.NewServer()
	strictHandler := api.NewStrictHandler(server, nil) //TODO: Middleware

	handler := api.HandlerWithOptions(strictHandler, api.StdHTTPServerOptions{
		BaseRouter: http.NewServeMux(),
		BaseURL:    "/api/v1",
	})

	srv := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	server.Log.Info("Starting server", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		server.Log.Error("server failed", "error", err)
	}
}
