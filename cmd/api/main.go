package main

import (
	"context"
	"go-web-template/internal/platform/config"
	"go-web-template/internal/platform/server"
	"go-web-template/internal/user"
	"log/slog"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	slog.Debug("Starting services")

	// handlers
	userHandler := user.NewHandler()

	// server
	srv := server.New(server.Config{
		Port:            cfg.Server.Port,
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 30 * time.Second,
	})
	srv.RegisterRoutes(userHandler.Routes)
	srv.Start()

	// Listen for the interrupt signal
	<-ctx.Done()
	stop()
	_ = srv.Shutdown(ctx)
}
