package respond

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func JSONError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

func BadRequest(w http.ResponseWriter, msg string) { JSONError(w, http.StatusBadRequest, msg) }
func BadGateway(w http.ResponseWriter, msg string) { JSONError(w, http.StatusBadGateway, msg) }
func ServerError(w http.ResponseWriter, _ error) {
	JSONError(w, http.StatusInternalServerError, "internal server error")
}
