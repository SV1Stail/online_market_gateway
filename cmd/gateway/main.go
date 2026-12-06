package main

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/SV1Stail/online_market_gateway/internal/backends/onlinemarket"
	"github.com/SV1Stail/online_market_gateway/internal/config"
	"github.com/SV1Stail/online_market_gateway/internal/httpgateway"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("HTTP gateway stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	configValue, err := config.Load()
	if err != nil {
		return err
	}
	rootContext, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	transportCredentials, err := gatewayTransportCredentials(configValue)
	if err != nil {
		return err
	}
	connection, err := grpc.NewClient(configValue.GRPCTarget, grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		return err
	}
	defer connection.Close()

	handler, err := httpgateway.New(rootContext, connection, httpgateway.Options{
		AllowedOrigins:     configValue.AllowedOrigins,
		TrustedProxyCIDRs:  configValue.TrustedProxyCIDRs,
		RequestTimeout:     configValue.RequestTimeout,
		HealthTimeout:      configValue.HealthTimeout,
		MaxRequestBodySize: configValue.MaxRequestBodySize,
	}, logger, onlinemarket.RegisterHandlers)
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", configValue.HTTPAddress)
	if err != nil {
		return err
	}
	defer listener.Close()

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       configValue.RequestTimeout + time.Second,
		WriteTimeout:      configValue.RequestTimeout + time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 * 1024,
	}
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.Serve(listener) }()
	logger.Info("HTTP gateway started", "address", configValue.HTTPAddress, "grpc_target", configValue.GRPCTarget)

	select {
	case <-rootContext.Done():
	case serveErr := <-serverDone:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			return serveErr
		}
	}

	shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), configValue.ShutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		_ = server.Close()
		return err
	}
	return nil
}

func gatewayTransportCredentials(configValue *config.Config) (credentials.TransportCredentials, error) {
	if configValue.GRPCInsecure {
		return insecure.NewCredentials(), nil
	}
	if configValue.GRPCCACertificate != "" {
		return credentials.NewClientTLSFromFile(configValue.GRPCCACertificate, configValue.GRPCServerName)
	}
	return credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: configValue.GRPCServerName,
	}), nil
}
