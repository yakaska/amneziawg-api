package vpnclient

import (
	"amneziawg-api/internal/netutils"
	"net/http"
)

func ListVpnClients(vpnClientService Service) func(writer http.ResponseWriter, request *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		vpnClients, err := vpnClientService.List(r.Context())
		if err != nil {
			netutils.WriteError(w, http.StatusInternalServerError, err)
			return
		}

		netutils.WriteJSON(w, http.StatusOK, vpnClients)
	}
}
