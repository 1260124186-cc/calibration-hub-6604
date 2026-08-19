package api

import (
	"context"
	"net/http"
	"time"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func (server *Server) withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		identifier := request.Header.Get("X-Request-ID")
		if identifier == "" {
			identifier = time.Now().UTC().Format("20060102T150405.000000000")
		}
		writer.Header().Set("X-Request-ID", identifier)
		contextValue := context.WithValue(request.Context(), requestIDKey, identifier)
		next.ServeHTTP(writer, request.WithContext(contextValue))
	})
}

func (server *Server) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "unexpected server failure"})
			}
		}()
		next.ServeHTTP(writer, request)
	})
}
