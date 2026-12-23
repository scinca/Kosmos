package auth

import (
	"context"
	"net/http"
	"strings"
	"uuid"
)

const KeyId = "id"

type TokenRepository interface {
	GetDeviceIdFromToken(string) (uuid.UUID, error)
}

type Server struct {
	tr TokenRepository
}

func (s *Server) bearerAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		deviceId, err := s.tr.GetDeviceIdFromToken(token)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), KeyId, deviceId)))
	})
}

func certificateAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deviceId := r.Header.Get("Device-Id")
		if deviceId == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), KeyId, deviceId)))
	})
}
