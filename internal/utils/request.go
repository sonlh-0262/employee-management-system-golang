package utils

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func ParseID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, NewAppError(http.StatusBadRequest, "Invalid id")
	}
	return id, nil
}

func ParseQueryInt(r *http.Request, key string, defaultValue int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, NewAppError(http.StatusBadRequest, "Invalid "+key)
	}
	return number, nil
}

func DecodeJSON(r *http.Request, target any) error {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return NewAppError(http.StatusBadRequest, "Invalid request body")
	}
	return nil
}
