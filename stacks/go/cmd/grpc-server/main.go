// AEEF Production Tier – gRPC Server Entrypoint
//
// Starts a gRPC server on :9090 with the AEEF unary interceptor,
// an HTTP health-check server on :8081, and handles graceful shutdown.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpclib "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	aeefgrpc "aeef-production-go/internal/grpc"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	grpcPort := envOrDefault("GRPC_PORT", "9090")
	healthPort := envOrDefault("HEALTH_PORT", "8081")

	// ── gRPC Server ──────────────────────────────────────────────────
	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		slog.Error("failed to listen on gRPC port", "port", grpcPort, "error", err)
		os.Exit(1)
	}

	grpcServer := grpclib.NewServer(
		grpclib.UnaryInterceptor(aeefgrpc.AEEFUnaryInterceptor()),
	)

	// Register gRPC health service
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	// Enable server reflection for debugging (disable in hardened prod if needed)
	reflection.Register(grpcServer)

	// Register application services here:
	// pb.RegisterMyServiceServer(grpcServer, &myServiceImpl{})

	// ── HTTP Health Check Server ─────────────────────────────────────
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"serving","grpc_port":%q,"timestamp":%q}`, grpcPort, time.Now().UTC().Format(time.RFC3339))
	})
	healthMux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"ready":true}`)
	})

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", healthPort),
		Handler:      healthMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	// ── Start servers ────────────────────────────────────────────────
	errCh := make(chan error, 2)

	go func() {
		slog.Info("gRPC server starting", "port", grpcPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			errCh <- fmt.Errorf("gRPC server error: %w", err)
		}
	}()

	go func() {
		slog.Info("health check server starting", "port", healthPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("health server error: %w", err)
		}
	}()

	// ── Graceful Shutdown ────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		slog.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		slog.Error("server error, initiating shutdown", "error", err)
	}

	slog.Info("starting graceful shutdown")

	// Stop gRPC server gracefully (drains in-flight RPCs)
	grpcServer.GracefulStop()
	slog.Info("gRPC server stopped")

	// Shutdown HTTP health server with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("health server shutdown error", "error", err)
	} else {
		slog.Info("health server stopped")
	}

	slog.Info("AEEF gRPC server shutdown complete")
}

// envOrDefault returns the value of an environment variable or a default.
func envOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
