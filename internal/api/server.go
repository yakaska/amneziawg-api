package api

import (
	vpnClientRepository "amneziawg-api/internal/vpnclient/repository"
	vpnClientService "amneziawg-api/internal/vpnclient/service"
	vpnServerRepository "amneziawg-api/internal/vpnserver/repository"
	vpnServerService "amneziawg-api/internal/vpnserver/service"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewServer(postgres *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	vpnClientRepo := vpnClientRepository.NewVpnClientRepository(postgres)
	vpnClientSvc := vpnClientService.NewVpnClientsService(vpnClientRepo)

	vpnServerRepo := vpnServerRepository.NewVpnServerRepository(postgres)
	vpnServerSvc := vpnServerService.NewVpnServerService(vpnServerRepo)

	addRoutes(mux, vpnClientSvc, vpnServerSvc)

	return mux
}
