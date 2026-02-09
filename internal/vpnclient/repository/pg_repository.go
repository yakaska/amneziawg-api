package repository

import (
	"amneziawg-api/internal/models"
	"amneziawg-api/internal/vpnclient"
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type vpnClientRepo struct {
	db *pgxpool.Pool
}

func NewVpnClientRepository(db *pgxpool.Pool) vpnclient.Repository {
	return &vpnClientRepo{db: db}
}

func (v vpnClientRepo) List(ctx context.Context) ([]*models.VpnClientListItem, error) {
	rows, err := v.db.Query(ctx, selectAllVpnClients)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vpnClients, err := pgx.CollectRows(
		rows,
		pgx.RowToAddrOfStructByName[models.VpnClientListItem],
	)
	if err != nil {
		return nil, err
	}

	return vpnClients, nil
}

func (v vpnClientRepo) Get(ctx context.Context, id int) (*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) Create(ctx context.Context, c models.VpnClient) (*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) UpdateExpiration(ctx context.Context, id int, expiresAt *time.Time) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) Delete(ctx context.Context, id int) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) Expiring(ctx context.Context, days int) ([]*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) SetTrafficLimit(ctx context.Context, id int, limitBytes *int64) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientRepo) Overlimit(ctx context.Context) ([]*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}
