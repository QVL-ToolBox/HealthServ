package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const (
	portEnvVar          = "HEALTH_PORT"
	defaultPort         = "8130"
	pollIntervalEnvVar  = "HEALTH_POLL_INTERVAL"
	defaultPollInterval = 10 * time.Second
	pollTimeout         = 3 * time.Second
	servicesFilePath    = "services.json"
	readTimeout         = 5 * time.Second
	writeTimeout        = 10 * time.Second
	idleTimeout         = 60 * time.Second
	shutdownTimeout     = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("health: %v", err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	services, err := loadServices(servicesFilePath)
	if err != nil {
		return fmt.Errorf("load services: %w", err)
	}

	monitor := newMonitor(services, pollInterval(), pollTimeout)
	go monitor.Run(ctx)

	server := &http.Server{
		Addr:         ":" + listenPort(),
		Handler:      newRouter(monitor),
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("health: listening on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		return shutdown(server)
	}
}

func shutdown(server *http.Server) error {
	log.Println("health: shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	log.Println("health: stopped")
	return nil
}

func listenPort() string {
	if port := os.Getenv(portEnvVar); port != "" {
		return port
	}
	return defaultPort
}

func pollInterval() time.Duration {
	raw := os.Getenv(pollIntervalEnvVar)
	if raw == "" {
		return defaultPollInterval
	}

	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		return defaultPollInterval
	}
	return time.Duration(seconds) * time.Second
}
