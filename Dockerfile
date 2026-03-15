# syntax=docker/dockerfile:1.7

# =============================================================================
# Многоступенчатая сборка Docker (Multi-stage build)
# =============================================================================
#
# Stage 1 (build): Go тулчейн (~1 ГБ) компилирует приложение в статический бинарник.
# Stage 2 (final): Scratch-образ (~10 МБ) содержит ТОЛЬКО бинарник.
#
# Зачем multi-stage?
#   - Финальный образ не содержит Go тулчейн, shell, пакетный менеджер.
#   - Минимальная поверхность атаки — нечего эксплуатировать при компрометации контейнера.
#   - Быстро скачивается и деплоится (10 МБ против 1 ГБ).
# =============================================================================

ARG GO_VERSION=1.25
ARG TARGETOS
ARG TARGETARCH

# ============================
# Stage 1: Сборка
# ============================

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build

# ca-certificates: нужны для HTTPS-запросов (если приложение вызывает внешние API).
# tzdata: база данных часовых поясов для time.LoadLocation() — без неё
# операции с таймзонами упадут в scratch-образе (в котором нет пакетов ОС).
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /src

# Сначала копируем файлы зависимостей — Docker кэширует этот слой.
# Последующие сборки пропустят `go mod download` если go.mod/go.sum не изменились.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0: собираем полностью статический бинарник без C-зависимостей.
#   Обязательно для scratch — в scratch нет libc.
# -trimpath: убирает локальные пути файлов из бинарника (воспроизводимые сборки).
# -ldflags="-s -w": убирает debug-символы и DWARF-информацию — уменьшает размер
#   бинарника на ~30% без влияния на runtime-поведение.
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /bin/app ./cmd/service

# ============================
# Stage 2: Финальный (scratch)
# ============================

# Scratch = пустой образ. Нет shell, нет ls, нет cat, нет пакетного менеджера.
# В этом образе есть ТОЛЬКО то, что мы явно COPY в него.
FROM --platform=$BUILDPLATFORM scratch AS final

WORKDIR /

# Копируем CA-сертификаты, чтобы приложение могло делать HTTPS-запросы.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Копируем данные часовых поясов, чтобы time.LoadLocation("Europe/Moscow") работал.
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
# Скомпилированный Go-бинарник — всё приложение целиком.
COPY --from=build /bin/app /app

# Запуск от non-root пользователя для безопасности. UID 10001 не существует в образе
# (в scratch нет /etc/passwd), но ядру важен только числовой ID.
USER 10001:10001

CMD ["/app"]
