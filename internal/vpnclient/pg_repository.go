package vpnclient

import (
	"amneziawg-api/internal/models"
	"context"
	"time"
)

type Repository interface {
	List(ctx context.Context) ([]*models.VpnClientListItem, error)
	Get(ctx context.Context, id int) (*models.VpnClient, error)
	Create(ctx context.Context, c models.VpnClient) (*models.VpnClient, error)
	UpdateStatus(ctx context.Context, id int, status string) error
	UpdateExpiration(ctx context.Context, id int, expiresAt *time.Time) error
	Delete(ctx context.Context, id int) error
	Expiring(ctx context.Context, days int) ([]*models.VpnClient, error)
	SetTrafficLimit(ctx context.Context, id int, limitBytes *int64) error
	Overlimit(ctx context.Context) ([]*models.VpnClient, error)
}
