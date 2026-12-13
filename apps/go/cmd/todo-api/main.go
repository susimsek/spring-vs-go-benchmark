package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	_ "net/http/pprof" //nolint:gosec // Profiling is opt-in via PPROF_ADDR and runs on a separate listener.
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/susimsek/todo-api/internal/config"
	"github.com/susimsek/todo-api/internal/controller"
	"github.com/susimsek/todo-api/internal/repository"
	"github.com/susimsek/todo-api/internal/security"
	"github.com/susimsek/todo-api/internal/service"
	"github.com/susimsek/todo-api/internal/telemetry"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := healthcheck(); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	applicationStartedAt := time.Now()
	settings, err := config.Load()
	if err != nil {
		return err
	}
	tokens, err := security.NewManager(settings.JWTSecret, settings.JWTIssuer, settings.JWTTTLSeconds, settings.RefreshTokenTTLSeconds)
	if err != nil {
		return err
	}

	shutdownTelemetry, err := telemetry.Start(context.Background())
	if err != nil {
		return fmt.Errorf("initialize telemetry: %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTelemetry(ctx); err != nil {
			log.Printf("shut down telemetry: %v", err)
		}
	}()
	stopProfiling, err := telemetry.StartProfiling()
	if err != nil {
		return err
	}
	defer func() {
		if err := stopProfiling(); err != nil {
			log.Printf("stop profiling: %v", err)
		}
	}()

	startupContext, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()
	todoRepository, err := repository.NewPostgres(startupContext, settings.DatabaseURL, settings.DBPoolMaxConns, settings.DBPoolMinConns)
	if err != nil {
		return err
	}
	defer todoRepository.Close()

	if settings.PprofAddress != "" {
		go servePprof(settings.PprofAddress)
	}

	cache, err := service.NewCache(time.Duration(settings.CacheTTLSeconds) * time.Second)
	if err != nil {
		return err
	}
	defer cache.Close()
	application := service.NewWithCache(todoRepository, tokens, cache)
	api := controller.NewServer(application, tokens).Handler()
	telemetry.RecordApplicationStartedTime(time.Since(applicationStartedAt))
	api.Hooks().OnListen(func(fiber.ListenData) error {
		telemetry.RecordApplicationReadyTime(time.Since(applicationStartedAt))
		return nil
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cleanupCtx, cancelCleanup := context.WithCancel(context.Background())
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		interval := time.Duration(settings.RefreshTokenCleanupIntervalSeconds) * time.Second
		timer := time.NewTimer(interval)
		defer timer.Stop()
		for {
			select {
			case <-cleanupCtx.Done():
				return
			case <-timer.C:
				if err := todoRepository.CleanupRefreshTokens(cleanupCtx); err != nil && cleanupCtx.Err() == nil {
					log.Printf("clean up refresh tokens: %v", err)
				}
				timer.Reset(interval)
			}
		}
	}()
	defer func() { cancelCleanup(); <-cleanupDone }()

	serverError := make(chan error, 1)
	go func() {
		log.Printf("Go ToDo API listening on :%s", settings.Port)
		serverError <- api.Listen(net.JoinHostPort("", settings.Port))
	}()

	select {
	case err := <-serverError:
		if err != nil {
			return fmt.Errorf("HTTP server: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := api.ShutdownWithContext(shutdownContext); err != nil {
			return fmt.Errorf("HTTP shutdown: %w", err)
		}
		return nil
	}
}

func servePprof(address string) {
	server := &http.Server{
		Addr:              address,
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("pprof listener stopped: %v", err)
	}
}

func healthcheck() error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, settings.HealthcheckURL, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("health endpoint returned %s", response.Status)
	}
	return nil
}
