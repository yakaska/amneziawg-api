package repository

import (
	"amneziawg-api/internal/models"
	"amneziawg-api/internal/vpnserver"
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type vpnServerRepo struct {
	db *pgxpool.Pool
}

func NewVpnServerRepository(db *pgxpool.Pool) vpnserver.Repository {
	return &vpnServerRepo{db: db}
}

func (v vpnServerRepo) List(ctx context.Context) ([]*models.VpnServerListItem, error) {
	rows, err := v.db.Query(ctx, selectAllVpnServers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vpnServers, err := pgx.CollectRows(
		rows,
		pgx.RowToAddrOfStructByName[models.VpnServerListItem],
	)
	if err != nil {
		return nil, err
	}

	return vpnServers, nil
}

func (v vpnServerRepo) Get(ctx context.Context, id int) (*models.VpnServer, error) {
	row := v.db.QueryRow(ctx, selectVpnServerByID, id)

	var vpnServer models.VpnServer
	if err := row.Scan(
		&vpnServer.ID,
		&vpnServer.UserID,
		&vpnServer.Name,
		&vpnServer.Host,
		&vpnServer.Port,
		&vpnServer.Username,
		&vpnServer.Password,
		&vpnServer.ContainerName,
		&vpnServer.VpnPort,
		&vpnServer.VpnSubnet,
		&vpnServer.ServerPublicKey,
		&vpnServer.PresharedKey,
		&vpnServer.AwgParams,
		&vpnServer.Status,
		&vpnServer.DeployedAt,
		&vpnServer.LastCheckAt,
		&vpnServer.ErrorMessage,
		&vpnServer.CreatedAt,
		&vpnServer.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &vpnServer, nil
}

func (v vpnServerRepo) Create(ctx context.Context, c *models.VpnServer) (*models.VpnServer, error) {
	row := v.db.QueryRow(
		ctx,
		createVpnServer,
		c.UserID,
		c.Name,
		c.Host,
		c.Port,
		c.Username,
		c.Password,
	)

	var vpnServer models.VpnServer
	if err := row.Scan(
		&vpnServer.ID,
		&vpnServer.UserID,
		&vpnServer.Name,
		&vpnServer.Host,
		&vpnServer.Port,
		&vpnServer.ContainerName,
		&vpnServer.VpnPort,
		&vpnServer.VpnSubnet,
		&vpnServer.Status,
		&vpnServer.CreatedAt,
		&vpnServer.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &vpnServer, nil
}

func (v vpnServerRepo) Delete(ctx context.Context, id int) error {
	_, err := v.db.Exec(ctx, deleteVpnServerByID, id)
	return err
}

func (v vpnServerRepo) GetClients(ctx context.Context, id int) ([]*models.VpnClient, error) {
	rows, err := v.db.Query(ctx, selectServerClients, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []*models.VpnClient
	for rows.Next() {
		var client models.VpnClient
		if err := rows.Scan(
			&client.ID,
			&client.ServerID,
			&client.UserID,
			&client.Name,
			&client.ClientIP,
			&client.Config,
			&client.QRCode,
			&client.Status,
			&client.ExpiresAt,
			&client.CreatedAt,
			&client.UpdatedAt,
		); err != nil {
			return nil, err
		}
		clients = append(clients, &client)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return clients, nil
}
