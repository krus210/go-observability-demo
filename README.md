# Go Observability Demo

Полный, рабочий пример стека наблюдаемости (observability) для Go-сервиса:
**Prometheus + Grafana + Loki + Promtail + Структурированное логирование (slog)**.

## Быстрый старт

```bash
docker-compose up -d
```

Откройте Grafana: [http://localhost:3000](http://localhost:3000) (логин: `admin` / `admin`).

Дашборды провизионированы и покажут данные через 1-2 минуты благодаря встроенному симулятору трафика.

## Что внутри

### Стек наблюдаемости (всего ~1 ГБ RAM)

| Сервис     | Роль                             | Лимит памяти | Порт |
|------------|----------------------------------|-------------|------|
| App        | Go HTTP-сервис                   | 128 МБ      | 8080 |
| Prometheus | Сбор метрик (pull-модель)        | 512 МБ      | -    |
| Grafana    | Дашборды и визуализация          | 256 МБ      | 3000 |
| Loki       | Агрегация логов                  | 256 МБ      | -    |
| Promtail   | Пересылка логов из Docker        | 64 МБ       | -    |

### Демонстрируемые типы метрик

| Тип         | Метрика                          | Файл                           |
|-------------|----------------------------------|--------------------------------|
| Counter     | `new_users_total`                | `internal/metrics/metrics.go`  |
| CounterVec  | `errors_total{type=...}`         | `internal/metrics/metrics.go`  |
| CounterVec  | `requests_total{endpoint=...}`   | `internal/metrics/metrics.go`  |
| CounterVec  | `clear_total{type=...}`          | `internal/metrics/metrics.go`  |
| Histogram   | `request_duration_seconds`       | `internal/metrics/metrics.go`  |
| Histogram   | `context_messages`               | `internal/metrics/metrics.go`  |

### Ключевые паттерны

- **Пре-инициализация лейблов** (`metrics.InitLabels()`) — решает проблему нулевых значений при `increase()` на свежих счётчиках
- **Структурированное JSON-логирование** (`slog.NewJSONHandler`) — Promtail автоматически парсит поля `level`, `msg`, `time`
- **Отдельный порт для метрик** (`:9091`) — Prometheus опрашивает метрики не мешая трафику приложения
- **Graceful shutdown** — правильный порядок: остановить HTTP → остановить метрики → выход
- **Чистая архитектура** — слои handler → usecase → metrics показывают, где живут метрики в реальном проекте

## Архитектура

```
┌─────────────────────────────────┐
│         HTTP Handlers           │  internal/delivery/http/
│  /api/register, /api/message,   │  handler.go, middleware.go
│  /api/clear, /api/health        │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│         Слой Usecase            │  internal/usecase/
│  RegisterUser, HandleMessage,   │  usecase.go
│  ClearChat                      │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│       Метрики Prometheus        │  internal/metrics/
│  Counter, CounterVec, Histogram │  metrics.go
└─────────────────────────────────┘
```

**Симулятор** (`internal/simulator/simulator.go`) вызывает методы usecase в фоне,
генерируя реалистичный трафик, чтобы дашборды Grafana сразу наполнялись данными.

## Дашборды Grafana

### Service Overview
Новые пользователи, общее число запросов, ошибки, среднее время ответа — с отображением за 24ч и графиками временных рядов.

### Performance
Среднее/p95 время ответа, RPM, разбивка ошибок, heatmap длительности запросов.

## Ключевые файлы

| Файл | Что изучить |
|------|-------------|
| `internal/metrics/metrics.go` | Как определять Counter, CounterVec, Histogram через `promauto` |
| `internal/usecase/usecase.go` | Где записывать метрики в бизнес-логике |
| `internal/delivery/http/handler.go` | Слой HTTP-обработчиков, делегирующий в usecase |
| `internal/delivery/http/middleware.go` | Recovery + logging middleware для `net/http` |
| `internal/simulator/simulator.go` | Паттерн фоновой генерации трафика |
| `cmd/service/main.go` | Настройка slog, сервер метрик, graceful shutdown |
| `config/prometheus/prometheus.yml` | Конфигурация scrape Prometheus |
| `config/promtail/promtail-config.yaml` | Docker SD + пайплайн парсинга JSON-логов |
| `config/grafana/dashboards/*.json` | Определения дашбордов Grafana с PromQL-запросами |

## Ручное тестирование

```bash
# Проверка здоровья
curl http://localhost:8080/api/health

# Регистрация пользователя
curl -X POST http://localhost:8080/api/register

# Отправка сообщения
curl -X POST http://localhost:8080/api/message \
  -H 'Content-Type: application/json' \
  -d '{"text": "hello"}'

# Очистка чата
curl -X POST http://localhost:8080/api/clear

# Просмотр сырых метрик Prometheus
curl http://localhost:9091/metrics
```

## Лицензия

MIT
