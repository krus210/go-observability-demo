package http

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"go-observability-demo/internal/usecase"
)

// Handler — слой доставки (HTTP). Делегирует обработку в usecase-сервис
// и преобразует результаты в HTTP-ответы.
type Handler struct {
	service *usecase.Service
	logger  *slog.Logger
}

func NewHandler(service *usecase.Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// RegisterRoutes привязывает все эндпоинты к переданному mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/register", h.handleRegister)
	mux.HandleFunc("POST /api/message", h.handleMessage)
	mux.HandleFunc("POST /api/clear", h.handleClear)
	mux.HandleFunc("GET /api/health", h.handleHealth)
}

type messageRequest struct {
	Text string `json:"text"`
}

type messageResponse struct {
	Reply string `json:"reply"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	if err := h.service.RegisterUser(r.Context()); err != nil {
		h.writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
		return
	}
	h.writeJSON(w, http.StatusCreated, map[string]string{"status": "registered"})
}

func (h *Handler) handleMessage(w http.ResponseWriter, r *http.Request) {
	var req messageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	reply, err := h.service.HandleMessage(r.Context(), req.Text)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
		return
	}

	h.writeJSON(w, http.StatusOK, messageResponse{Reply: reply})
}

func (h *Handler) handleClear(w http.ResponseWriter, r *http.Request) {
	if err := h.service.ClearChat(r.Context()); err != nil {
		h.writeJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.logger.Error("failed to write response", "err", err)
	}
}
