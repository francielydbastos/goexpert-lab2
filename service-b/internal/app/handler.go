package app

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cep := strings.Trim(r.URL.Path, "/")
	if cep == "" || strings.Contains(cep, "/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	result, err := h.svc.GetWeatherByCEP(r.Context(), cep)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidZipcode):
			writeError(w, http.StatusUnprocessableEntity, ErrInvalidZipcode.Error())
		case errors.Is(err, ErrZipcodeNotFound):
			writeError(w, http.StatusNotFound, ErrZipcodeNotFound.Error())
		default:
			log.Printf("GetWeatherByCEP error for CEP %s: %v", cep, err)
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}
