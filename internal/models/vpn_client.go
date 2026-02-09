package models

import (
	"net"
	"time"
)

type VpnClient struct {
	ID            int        `json:"id,omitempty"`
	ServerID      int        `json:"server_id,omitempty"`
	UserID        int        `json:"user_id,omitempty"`
	Name          string     `json:"name,omitempty"`
	ClientIP      net.IPNet  `json:"client_ip,omitempty"`
	PublicKey     string     `json:"public_key,omitempty"`
	PrivateKey    string     `json:"private_key,omitempty"`
	PresharedKey  string     `json:"preshared_key,omitempty"`
	Config        string     `json:"config,omitempty"`
	QRCode        string     `json:"qr_code,omitempty"`
	BytesSent     int64      `json:"bytes_sent,omitempty"`
	BytesReceived int64      `json:"bytes_received,omitempty"`
	LastHandshake *time.Time `json:"last_handshake,omitempty"`
	LastSyncAt    *time.Time `json:"last_sync_at,omitempty"`
	Status        string     `json:"status,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	CreatedAt     *time.Time `json:"created_at,omitempty"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
}

type VpnClientListItem struct {
	ID       int    `json:"id,omitempty" db:"id"`
	ServerID int    `json:"server_id,omitempty" db:"server_id"`
	UserID   int    `json:"user_id,omitempty" db:"user_id"`
	Name     string `json:"name,omitempty" db:"name"`
	ClientIP string `json:"client_ip,omitempty" db:"client_ip"`
	Config   string `json:"config,omitempty" db:"config"`
	QRCode   string `json:"qr_code,omitempty" db:"qr_code"`
}
