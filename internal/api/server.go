package api

import (
	"amneziawg-api/internal/storage"
	"net/http"
)

func NewServer(clientStorage storage.ClientStorage) http.Handler {
	mux := http.NewServeMux()

	addRoutes(mux, clientStorage)

	return mux
}
