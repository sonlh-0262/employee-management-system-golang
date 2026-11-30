package utils

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("write response error:", err)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		WriteJSON(w, appErr.Code, appErr)
		return
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		WriteJSON(w, http.StatusGatewayTimeout, NewAppError(http.StatusGatewayTimeout, "Request timeout"))
		return
	}

	log.Println("internal error:", err)
	WriteJSON(w, http.StatusInternalServerError, NewAppError(http.StatusInternalServerError, "Internal server error"))
}
