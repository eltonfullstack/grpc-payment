package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"paymentgrpc/internal/bootstrap"
	"paymentgrpc/internal/config"

	"google.golang.org/grpc"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Application lifecycle context.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// Initialize application dependencies.
	app, err := bootstrap.New(cfg)
	if err != nil {
		return fmt.Errorf("initialize application: %w", err)
	}

	// Ensure application resources are released.
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			shutdownTimeout,
		)
		defer cancel()

		if err := app.Close(shutdownCtx); err != nil {
			slog.Error("application shutdown failed", "error", err)
		}
	}()

	// Start TCP listener.
	address := ":" + cfg.GRPCPort

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("start grpc listener: %w", err)
	}
	defer listener.Close()

	// Start gRPC server.
	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- app.GRPCServer.Serve(listener)
	}()

	slog.Info(
		"grpc server started",
		"address", address,
	)

	// Wait for shutdown signal or server failure.
	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")

		return nil

	case err := <-serverErrors:
		if errors.Is(err, grpc.ErrServerStopped) {
			slog.Info("grpc server stopped")
			return nil
		}

		return fmt.Errorf("grpc server failed: %w", err)
	}
}
