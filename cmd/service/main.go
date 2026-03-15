package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	delivery "go-observability-demo/internal/delivery/http"
	"go-observability-demo/internal/metrics"
	"go-observability-demo/internal/simulator"
	"go-observability-demo/internal/usecase"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Структурированный JSON-логгер — Promtail автоматически парсит эти поля.
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(logHandler).With("service", "demo")

	// Пре-инициализация всех лейблов метрик, чтобы Prometheus возвращал нули,
	// а не отсутствующие значения сразу после старта.
	metrics.InitLabels()

	// Слой бизнес-логики (usecase)
	svc := usecase.NewService(logger)

	// Слой доставки (HTTP handlers)
	handler := delivery.NewHandler(svc, logger)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Оборачиваем middleware: сначала recovery, потом логирование.
	wrapped := delivery.RecoveryMiddleware(logger,
		delivery.LoggingMiddleware(logger, mux),
	)

	appServer := &http.Server{Addr: ":8080", Handler: wrapped}

	// Сервер метрик на отдельном порту — Prometheus опрашивает его.
	metricsServer := &http.Server{Addr: ":9091", Handler: promhttp.Handler()}

	// Запуск сервера метрик
	go func() {
		logger.Info("starting metrics server", "addr", ":9091")
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("metrics server error", "error", err)
		}
	}()

	// Запуск HTTP-сервера
	go func() {
		logger.Info("starting http server", "addr", ":8080")
		if err := appServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
		}
	}()

	// Запуск симулятора трафика, чтобы дашборды сразу показывали данные.
	go simulator.Run(ctx, svc, logger)

	logger.Info("service started successfully")

	// ========================
	// Graceful shutdown
	// ========================

	<-ctx.Done()
	logger.Info("shutdown signal received, starting graceful shutdown")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Прекращаем приём новых запросов
	if err := appServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown http server", "err", err)
	}

	// Останавливаем сервер метрик
	metricsCtx, metricsCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer metricsCancel()
	if err := metricsServer.Shutdown(metricsCtx); err != nil {
		logger.Error("failed to shutdown metrics server", "err", err)
	}

	logger.Info("graceful shutdown completed")
}
