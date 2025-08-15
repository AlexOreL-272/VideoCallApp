package server

import (
	"net/http"
	"videosvc/internal/hub"

	"go.uber.org/zap"
)

type Handler struct {
	appRedirectURL string
	Hub            hub.Hub
	logger         *zap.Logger
}

func NewHandler(
	appRedirectURL string,
	hub hub.Hub,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		appRedirectURL: appRedirectURL,
		Hub:            hub,
		logger:         logger,
	}
}

func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("pong"))
}
