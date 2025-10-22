package handlers

import (
	"net/http"
	"regexp"
	"strings"

	"converter/internal/respond"
)

var (
	reAmount = regexp.MustCompile(`^[0-9]{1,9}([.,][0-9]+)?$`)
	reCode   = regexp.MustCompile(`^[A-Z]{3}$`)
)

// GET /api/convert?amount=123.45&from=USD&to=EUR
// 200: {amount,from,to,rate,result,timestamp}
func (h *Handlers) Convert(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rawAmount := strings.TrimSpace(q.Get("amount"))
	from := strings.ToUpper(strings.TrimSpace(q.Get("from")))
	to := strings.ToUpper(strings.TrimSpace(q.Get("to")))

	if !reAmount.MatchString(rawAmount) {
		respond.BadRequest(w, "amount must have up to 9 digits before decimal (comma or dot allowed)")
		return
	}
	if !reCode.MatchString(from) || !reCode.MatchString(to) {
		respond.BadRequest(w, "from/to must be 3-letter currency codes (A-Z)")
		return
	}

	normalized := strings.ReplaceAll(rawAmount, ",", ".")

	rate, result, date, err := h.svc.Convert(r.Context(), from, to, normalized)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	respond.WriteJSON(w, http.StatusOK, map[string]any{
		"amount":    rawAmount,
		"from":      from,
		"to":        to,
		"rate":      rate,
		"result":    result,
		"timestamp": date,
	})
}
