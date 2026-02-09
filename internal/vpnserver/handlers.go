package vpnserver

import (
	"amneziawg-api/internal/models"
	"amneziawg-api/internal/netutils"
	"net/http"
	"strconv"
	"time"
)

func ListVpnServers(vpnServerService Service) func(writer http.ResponseWriter, request *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		vpnServers, err := vpnServerService.List(r.Context())
		if err != nil {
			netutils.WriteError(w, http.StatusInternalServerError, err)
			return
		}

		netutils.WriteJSON(w, http.StatusOK, vpnServers)
	}
}

func GetVpnServer(vpnServerService Service) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			netutils.WriteError(w, http.StatusBadRequest, err)
			return
		}

		vpnServer, err := vpnServerService.Get(r.Context(), id)
		if err != nil {
			netutils.WriteError(w, http.StatusInternalServerError, err)
			return
		}

		type getResponse struct {
			ID            int        `json:"id,omitempty"`
			UserID        int        `json:"user_id,omitempty"`
			Name          string     `json:"name,omitempty"`
			Host          string     `json:"host,omitempty"`
			Port          int        `json:"port,omitempty"`
			ContainerName string     `json:"container_name,omitempty"`
			VpnPort       int        `json:"vpn_port,omitempty"`
			VpnSubnet     string     `json:"vpn_subnet,omitempty"`
			Status        string     `json:"status,omitempty"`
			CreatedAt     *time.Time `json:"created_at,omitempty"`
			UpdatedAt     *time.Time `json:"updated_at,omitempty"`
		}

		resp := getResponse{
			ID:            vpnServer.ID,
			UserID:        vpnServer.UserID,
			Name:          vpnServer.Name,
			Host:          vpnServer.Host,
			Port:          vpnServer.Port,
			ContainerName: vpnServer.ContainerName,
			VpnPort:       vpnServer.VpnPort,
			VpnSubnet:     vpnServer.VpnSubnet,
			Status:        vpnServer.Status,
			CreatedAt:     vpnServer.CreatedAt,
			UpdatedAt:     vpnServer.UpdatedAt,
		}

		netutils.WriteJSON(w, http.StatusOK, resp)
	}
}

func CreateVpnServer(vpnServerService Service) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		type createRequest struct {
			UserID   int    `json:"user_id"`
			Name     string `json:"name"`
			Host     string `json:"host"`
			Port     int    `json:"port"`
			Username string `json:"username"`
			Password string `json:"password"`
		}

		body, err := netutils.DecodeJSON[createRequest](r)
		if err != nil {
			netutils.WriteError(w, http.StatusBadRequest, err)
			return
		}

		vpnServer := &models.VpnServer{
			UserID:   body.UserID,
			Name:     body.Name,
			Host:     body.Host,
			Port:     body.Port,
			Username: body.Username,
			Password: body.Password,
		}

		vpnServer, err = vpnServerService.Create(r.Context(), vpnServer)
		if err != nil {
			netutils.WriteError(w, http.StatusInternalServerError, err)
			return
		}

		type createResponse struct {
			ID            int        `json:"id,omitempty"`
			UserID        int        `json:"user_id,omitempty"`
			Name          string     `json:"name,omitempty"`
			Host          string     `json:"host,omitempty"`
			Port          int        `json:"port,omitempty"`
			ContainerName string     `json:"container_name,omitempty"`
			VpnPort       int        `json:"vpn_port,omitempty"`
			VpnSubnet     string     `json:"vpn_subnet,omitempty"`
			Status        string     `json:"status,omitempty"`
			CreatedAt     *time.Time `json:"created_at,omitempty"`
			UpdatedAt     *time.Time `json:"updated_at,omitempty"`
		}

		resp := createResponse{
			ID:            vpnServer.ID,
			UserID:        vpnServer.UserID,
			Name:          vpnServer.Name,
			Host:          vpnServer.Host,
			Port:          vpnServer.Port,
			ContainerName: vpnServer.ContainerName,
			VpnPort:       vpnServer.VpnPort,
			VpnSubnet:     vpnServer.VpnSubnet,
			Status:        vpnServer.Status,
			CreatedAt:     vpnServer.CreatedAt,
			UpdatedAt:     vpnServer.UpdatedAt,
		}

		netutils.WriteJSON(w, http.StatusCreated, resp)
	}
}

func GetVpnServerClients(vpnServerService Service) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			netutils.WriteError(w, http.StatusBadRequest, err)
			return
		}

		clients, err := vpnServerService.GetClients(r.Context(), id)
		if err != nil {
			netutils.WriteError(w, http.StatusInternalServerError, err)
			return
		}

		type clientResponse struct {
			ID       int    `json:"id,omitempty"`
			ServerID int    `json:"server_id,omitempty"`
			UserID   int    `json:"user_id,omitempty"`
			Name     string `json:"name,omitempty"`
			ClientIP string `json:"client_ip,omitempty"`
			Config   string `json:"config,omitempty"`
			QRCode   string `json:"qr_code,omitempty"`
		}

		resp := make([]clientResponse, 0, len(clients))
		for _, client := range clients {
			resp = append(resp, clientResponse{
				ID:       client.ID,
				ServerID: client.ServerID,
				UserID:   client.UserID,
				Name:     client.Name,
				ClientIP: client.ClientIP.String(),
				Config:   client.Config,
				QRCode:   client.QRCode,
			})
		}

		netutils.WriteJSON(w, http.StatusOK, resp)
	}
}

func DeleteVpnServer(vpnServerService Service) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			netutils.WriteError(w, http.StatusBadRequest, err)
			return
		}

		if err := vpnServerService.Delete(r.Context(), id); err != nil {
			netutils.WriteError(w, http.StatusInternalServerError, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
