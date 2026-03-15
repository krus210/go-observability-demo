package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// ErrorsTotal — счётчик ошибок по типам (request_error, processing_error, timeout_error).
	ErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors by type",
		},
		[]string{"type"},
	)

	// RequestDuration — гистограмма времени обработки запросов (в секундах).
	RequestDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "request_duration_seconds",
			Help:    "Duration of request processing in seconds",
			Buckets: []float64{1, 2, 5, 10, 20, 30, 60, 120, 180},
		},
	)

	// RequestsTotal — счётчик входящих запросов по эндпоинтам.
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "requests_total",
			Help: "Total number of requests by endpoint",
		},
		[]string{"endpoint"},
	)

	// ClearTotal — счётчик операций очистки чата по типу.
	ClearTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "clear_total",
			Help: "Total number of clear commands by type",
		},
		[]string{"type"},
	)

	// NewUsersTotal — счётчик регистраций новых пользователей.
	NewUsersTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "new_users_total",
			Help: "Total number of newly registered users",
		},
	)

	// ContextMessages — гистограмма количества сообщений в контексте обработки.
	ContextMessages = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "context_messages",
			Help:    "Number of messages in the processing context",
			Buckets: []float64{1, 5, 10, 20, 50, 100, 200},
		},
	)
)

// Константы значений лейблов — храним в одном месте, чтобы избежать опечаток.
const (
	RequestError    = "request_error"
	ProcessingError = "processing_error"
	TimeoutError    = "timeout_error"

	EndpointRegister = "register"
	EndpointMessage  = "message"
	EndpointClear    = "clear"

	ClearType    = "clear"
	ClearYesType = "clear_yes"
)

// InitLabels пре-инициализирует все известные комбинации лейблов, чтобы
// Prometheus возвращал ноль (а не отсутствие данных) для счётчиков, которые
// ещё не инкрементировались. Без этого increase() на свежезапущенном
// сервисе не покажет данных до второго scrape.
func InitLabels() {
	ErrorsTotal.WithLabelValues(RequestError)
	ErrorsTotal.WithLabelValues(ProcessingError)
	ErrorsTotal.WithLabelValues(TimeoutError)

	RequestsTotal.WithLabelValues(EndpointRegister)
	RequestsTotal.WithLabelValues(EndpointMessage)
	RequestsTotal.WithLabelValues(EndpointClear)

	ClearTotal.WithLabelValues(ClearType)
	ClearTotal.WithLabelValues(ClearYesType)
}
