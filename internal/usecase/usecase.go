package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"go-observability-demo/internal/metrics"
)

// Service содержит слой бизнес-логики.
// В реальном проекте здесь были бы зависимости от репозиториев, API-клиентов и т.д.
type Service struct {
	logger *slog.Logger
}

func NewService(logger *slog.Logger) *Service {
	return &Service{logger: logger}
}

// HandleMessage симулирует обработку сообщения пользователя:
// записывает длительность, размер контекста и иногда возвращает ошибку.
func (s *Service) HandleMessage(ctx context.Context, text string) (string, error) {
	const api = "Usecase.HandleMessage"

	start := time.Now()

	// Симуляция переменной задержки обработки (0.5–15с)
	latency := 500 + rand.IntN(14500)
	select {
	case <-time.After(time.Duration(latency) * time.Millisecond):
	case <-ctx.Done():
		metrics.ErrorsTotal.WithLabelValues(metrics.TimeoutError).Inc()
		return "", fmt.Errorf("%s: %w", api, ctx.Err())
	}

	metrics.RequestDuration.Observe(time.Since(start).Seconds())

	// Симуляция размера контекста (1–50 сообщений)
	contextSize := 1 + rand.IntN(50)
	metrics.ContextMessages.Observe(float64(contextSize))
	metrics.RequestsTotal.WithLabelValues(metrics.EndpointMessage).Inc()

	// ~5% вероятность ошибки обработки
	if rand.IntN(100) < 5 {
		metrics.ErrorsTotal.WithLabelValues(metrics.ProcessingError).Inc()
		s.logger.Error(api, "err", "simulated processing error", "text_len", len(text))
		return "", fmt.Errorf("%s: simulated processing error", api)
	}

	s.logger.Info(api, "text_len", len(text), "context_size", contextSize, "latency_ms", latency)
	return fmt.Sprintf("Processed message with %d context messages in %dms", contextSize, latency), nil
}

// RegisterUser симулирует регистрацию нового пользователя.
func (s *Service) RegisterUser(ctx context.Context) error {
	const api = "Usecase.RegisterUser"

	metrics.NewUsersTotal.Inc()
	metrics.RequestsTotal.WithLabelValues(metrics.EndpointRegister).Inc()

	// ~3% вероятность ошибки запроса
	if rand.IntN(100) < 3 {
		metrics.ErrorsTotal.WithLabelValues(metrics.RequestError).Inc()
		s.logger.Error(api, "err", "simulated registration error")
		return fmt.Errorf("%s: simulated registration error", api)
	}

	s.logger.Info(api, "status", "registered")
	return nil
}

// ClearChat симулирует очистку чат-сессии.
func (s *Service) ClearChat(ctx context.Context) error {
	const api = "Usecase.ClearChat"

	metrics.ClearTotal.WithLabelValues(metrics.ClearType).Inc()
	metrics.RequestsTotal.WithLabelValues(metrics.EndpointClear).Inc()

	s.logger.Info(api, "status", "cleared")
	return nil
}
