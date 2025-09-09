package server

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pushinmain/observe-e-comm/services/auth/internal/handler/routes"
	"go.uber.org/zap"
)

// Server struct represents the main auth server.
type Server struct {
	srv    *http.Server
	router *routes.Router
	port   string
	logger *zap.Logger
}

func NewServer(router *routes.Router, port string, logger *zap.Logger) *Server {
	mux := router.Mux
	srv := &http.Server{
		Addr:         port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return &Server{
		srv:    srv,
		router: router,
		port:   port,
		logger: logger,
	}
}

func (s *Server) Run() error {
	s.logger.Info("sStarting auth server", zap.String("port", s.port))

	go func() {
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("sServer failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	s.logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.srv.Shutdown(ctx); err != nil {
		s.logger.Error("server forced to shutdown", zap.Error(err))
		return err
	}

	s.logger.Info("server stopped gracefully")
	return nil
}

func (s *Server) Stop(timeout time.Duration) error {
	s.logger.Info("stopping server via external call...")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		s.logger.Error("serrver shutdown error", zap.Error(err))

		if err := s.srv.Close(); err != nil {
			s.logger.Error("Server force close error", zap.Error(err))
		}
		return err
	}

	s.logger.Info("Server stopped")
	return nil
}
