package api

import (
	"amneziawg-api/internal/api/handlers"
	"amneziawg-api/internal/storage"
	"net/http"
)

func addRoutes(
	mux *http.ServeMux,
	clientStorage storage.ClientStorage,
) {
	mux.HandleFunc("POST /remote/ls", handlers.LsFolder())
	mux.HandleFunc("GET /api/client", handlers.GetClients(clientStorage))
	mux.HandleFunc("GET /api/client/{id}", handlers.GetClient(clientStorage))
	mux.HandleFunc("POST /api/client", handlers.AddClient(clientStorage))
	mux.HandleFunc("DELETE /api/client/{id}", handlers.DeleteClient(clientStorage))
}
