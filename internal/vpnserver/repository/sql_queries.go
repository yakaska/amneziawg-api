package repository

const (
	selectAllVpnServers = `select id, name, host, port, container_name,
		coalesce(vpn_port, 0) as vpn_port,
		coalesce(vpn_subnet, '') as vpn_subnet,
		status
		from vpn_servers`
	selectServerClients = `select id, server_id, user_id, name, client_ip, config, qr_code, status, expires_at, created_at, updated_at
		from vpn_clients
		where server_id = $1
		order by id`
	selectVpnServerByID = `select id, user_id, name, host, port, username, password, container_name,
		coalesce(vpn_port, 0) as vpn_port,
		coalesce(vpn_subnet, '') as vpn_subnet,
		coalesce(server_public_key, '') as server_public_key,
		coalesce(preshared_key, '') as preshared_key,
		coalesce(awg_params::text, '') as awg_params,
		status, deployed_at, last_check_at,
		coalesce(error_message, '') as error_message,
		created_at, updated_at
		from vpn_servers
		where id = $1`
	createVpnServer = `insert into vpn_servers (user_id, name, host, port, username, password)
		values ($1, $2, $3, $4, $5, $6)
		returning id, user_id, name, host, port, container_name,
			coalesce(vpn_port, 0) as vpn_port,
			coalesce(vpn_subnet, '') as vpn_subnet,
			status, created_at, updated_at`
	deleteVpnServerByID = `delete from vpn_servers where id = $1`
)
