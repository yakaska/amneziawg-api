package service

import (
	"amneziawg-api/internal/models"
	"amneziawg-api/internal/vpnclient"
	"context"
	"time"
)

type vpnClientsService struct {
	repo vpnclient.Repository
}

func NewVpnClientsService(repo vpnclient.Repository) vpnclient.Service {
	return &vpnClientsService{repo: repo}
}

func (v vpnClientsService) List(ctx context.Context) ([]*models.VpnClientListItem, error) {
	return v.repo.List(ctx)
}

func (v vpnClientsService) Get(ctx context.Context, id int) (*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) Create(ctx context.Context, c models.VpnClient) (*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) UpdateStatus(ctx context.Context, id int, status string) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) UpdateExpiration(ctx context.Context, id int, expiresAt *time.Time) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) Delete(ctx context.Context, id int) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) Expiring(ctx context.Context, days int) ([]*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) SetTrafficLimit(ctx context.Context, id int, limitBytes *int64) error {
	//TODO implement me
	panic("implement me")
}

func (v vpnClientsService) Overlimit(ctx context.Context) ([]*models.VpnClient, error) {
	//TODO implement me
	panic("implement me")
}
