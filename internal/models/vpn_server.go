package models

import "time"

type VpnServer struct {
	ID              int        `json:"id,omitempty"`
	UserID          int        `json:"user_id,omitempty"`
	Name            string     `json:"name,omitempty"`
	Host            string     `json:"host,omitempty"`
	Port            int        `json:"port,omitempty"`
	Username        string     `json:"username,omitempty"`
	Password        string     `json:"password,omitempty"`
	ContainerName   string     `json:"container_name,omitempty"`
	VpnPort         int        `json:"vpn_port,omitempty"`
	VpnSubnet       string     `json:"vpn_subnet,omitempty"`
	ServerPublicKey string     `json:"server_public_key,omitempty"`
	PresharedKey    string     `json:"preshared_key,omitempty"`
	AwgParams       string     `json:"awg_params,omitempty"`
	Status          string     `json:"status,omitempty"`
	DeployedAt      *time.Time `json:"deployed_at,omitempty"`
	LastCheckAt     *time.Time `json:"last_check_at,omitempty"`
	ErrorMessage    string     `json:"error_message,omitempty"`
	CreatedAt       *time.Time `json:"created_at,omitempty"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
}

type VpnServerListItem struct {
	ID            int    `json:"id,omitempty" db:"id"`
	Name          string `json:"name,omitempty" db:"name"`
	Host          string `json:"host,omitempty" db:"host"`
	Port          int    `json:"port,omitempty" db:"port"`
	ContainerName string `json:"container_name,omitempty" db:"container_name"`
	VpnPort       int    `json:"vpn_port,omitempty" db:"vpn_port"`
	VpnSubnet     string `json:"vpn_subnet,omitempty" db:"vpn_subnet"`
	Status        string `json:"status,omitempty" db:"status"`
}
