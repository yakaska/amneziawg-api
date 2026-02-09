package netutils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
}

func WriteJSON[T any](w http.ResponseWriter, status int, v T) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		return fmt.Errorf("WriteJSON json: %w", err)
	}
	return nil
}

func DecodeJSON[T any](r *http.Request) (T, error) {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return v, fmt.Errorf("DecodeJSON json: %w", err)
	}
	return v, nil
}

func WriteError(w http.ResponseWriter, status int, err error) {
	if err := WriteJSON(w, status, errorResponse{Error: err.Error()}); err != nil {
		log.Println(err)
	}
}
