package service

import (
	"amneziawg-api/internal/models"
	"amneziawg-api/internal/vpnserver"
	"context"
)

type vpnServerService struct {
	repo vpnserver.Repository
}

func NewVpnServerService(repo vpnserver.Repository) vpnserver.Service {
	return &vpnServerService{repo: repo}
}

func (v vpnServerService) List(ctx context.Context) ([]*models.VpnServerListItem, error) {
	return v.repo.List(ctx)
}

func (v vpnServerService) Get(ctx context.Context, id int) (*models.VpnServer, error) {
	return v.repo.Get(ctx, id)
}

func (v vpnServerService) Create(ctx context.Context, c *models.VpnServer) (*models.VpnServer, error) {
	return v.repo.Create(ctx, c)
}

func (v vpnServerService) Delete(ctx context.Context, id int) error {
	return v.repo.Delete(ctx, id)
}

func (v vpnServerService) GetClients(ctx context.Context, id int) ([]*models.VpnClient, error) {
	return v.repo.GetClients(ctx, id)
}
