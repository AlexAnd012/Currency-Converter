package handlers

import (
	"net/http"

	"converter/internal/respond"
)

// GET /api/currencies  200: [{code,name}, ...]
func (h *Handlers) Currencies(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCurrencies(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	respond.WriteJSON(w, http.StatusOK, items)
}
