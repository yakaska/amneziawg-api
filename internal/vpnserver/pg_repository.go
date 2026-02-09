package vpnserver

import (
	"amneziawg-api/internal/models"
	"context"
)

type Repository interface {
	List(ctx context.Context) ([]*models.VpnServerListItem, error)
	Get(ctx context.Context, id int) (*models.VpnServer, error)
	Create(ctx context.Context, c *models.VpnServer) (*models.VpnServer, error)
	Delete(ctx context.Context, id int) error
	GetClients(ctx context.Context, id int) ([]*models.VpnClient, error)
}
