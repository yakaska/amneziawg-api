package api

import (
	"amneziawg-api/internal/vpnclient"
	"amneziawg-api/internal/vpnserver"
	"net/http"
)

func addRoutes(
	mux *http.ServeMux,
	vpnClientService vpnclient.Service,
	vpnServerService vpnserver.Service,
) {
	mux.HandleFunc("GET /api/clients", vpnclient.ListVpnClients(vpnClientService))

	mux.HandleFunc("GET /api/servers", vpnserver.ListVpnServers(vpnServerService))
	mux.HandleFunc("GET /api/servers/{id}", vpnserver.GetVpnServer(vpnServerService))
	mux.HandleFunc("POST /api/servers", vpnserver.CreateVpnServer(vpnServerService))
	mux.HandleFunc("DELETE /api/servers/{id}", vpnserver.DeleteVpnServer(vpnServerService))
	mux.HandleFunc("GET /api/servers/{id}/clients", vpnserver.GetVpnServerClients(vpnServerService))
}
