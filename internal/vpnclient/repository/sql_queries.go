package repository

const (
	selectAllVpnClients = `select id, server_id, user_id, name, client_ip::text as client_ip, config, qr_code from vpn_clients`
)
