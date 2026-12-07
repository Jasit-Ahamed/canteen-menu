package httpx

import (
	"canteen-menu/internal/apperr"
	
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, err error) {
	
	ae := apperr.From(err)
	WriteJSON(w, ae.Status, map[string]string{
		"error":   ae.Code,
		"message": ae.Message,
	})
}
