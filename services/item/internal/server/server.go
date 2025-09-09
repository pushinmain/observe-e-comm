package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type Server struct {
	logger  *zap.Logger
	handler http.Handler
	port    string
	srv     *http.Server
}

func NewServer(logger *zap.Logger, port string, handler http.Handler) *Server {
	return &Server{
		logger:  logger,
		handler: handler,
		port:    port,
	}
}

func (s *Server) Run() error {
	s.srv = &http.Server{
		Addr:    ":" + s.port,
		Handler: s.handler,
	}

	s.logger.Info("starting HTTP server", zap.String("port", s.port))

	if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

func (s *Server) Stop() {
	if s.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.srv.Shutdown(ctx); err != nil {
			s.logger.Error("failed to shutdown server gracefully", zap.Error(err))
		}
	}
}
