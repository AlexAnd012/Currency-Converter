package handlers

import (
	"log/slog"
	"net/http"

	"converter/internal/respond"
	"converter/internal/service"
)

type Handlers struct {
	svc service.ConverterService
	log *slog.Logger
}

func New(svc service.ConverterService, log *slog.Logger) *Handlers {
	return &Handlers{svc: svc, log: log}
}

// Единый маппинг ошибок сервиса
func (h *Handlers) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case service.IsInvalidArgs(err):
		if h.log != nil {
			h.log.Warn("bad request", "path", r.URL.Path, "err", err)
		}
		respond.BadRequest(w, err.Error())
	case service.IsUpstream(err):
		if h.log != nil {
			h.log.Error("upstream error", "path", r.URL.Path, "err", err)
		}
		respond.BadGateway(w, "conversion failed")
	default:
		if h.log != nil {
			h.log.Error("internal error", "path", r.URL.Path, "err", err)
		}
		respond.ServerError(w, err)
	}
}
