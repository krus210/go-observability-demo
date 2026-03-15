package simulator

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"

	"go-observability-demo/internal/usecase"
)

// Run запускает фоновые горутины, генерирующие реалистичный трафик,
// чтобы дашборды Grafana показывали данные сразу после docker-compose up.
// Блокирует выполнение до отмены ctx.
func Run(ctx context.Context, svc *usecase.Service, logger *slog.Logger) {
	logger.Info("simulator started")

	go simulateMessages(ctx, svc, logger)
	go simulateRegistrations(ctx, svc, logger)
	go simulateClears(ctx, svc, logger)

	<-ctx.Done()
	logger.Info("simulator stopped")
}

func simulateMessages(ctx context.Context, svc *usecase.Service, logger *slog.Logger) {
	for {
		delay := 1 + rand.IntN(5)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(delay) * time.Second):
			_, _ = svc.HandleMessage(ctx, "simulated user message")
		}
	}
}

func simulateRegistrations(ctx context.Context, svc *usecase.Service, logger *slog.Logger) {
	for {
		delay := 10 + rand.IntN(20)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(delay) * time.Second):
			_ = svc.RegisterUser(ctx)
		}
	}
}

func simulateClears(ctx context.Context, svc *usecase.Service, logger *slog.Logger) {
	for {
		delay := 20 + rand.IntN(40)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(delay) * time.Second):
			_ = svc.ClearChat(ctx)
		}
	}
}
