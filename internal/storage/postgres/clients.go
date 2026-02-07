package postgres

import (
	"amneziawg-api/internal/client"
	"amneziawg-api/internal/storage"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ClientStorage struct {
	pool *pgxpool.Pool
}

func (c ClientStorage) Get(ctx context.Context, id int) (*client.Client, error) {
	selectClientsQuery := `
			SELECT clients.id, clients.name, clients.age 
			FROM clients WHERE clients.id = $1
    `

	var cl client.Client
	row := c.pool.QueryRow(ctx, selectClientsQuery, id)

	err := row.Scan(&cl.Id, &cl.Name, &cl.Age)
	if err != nil {
		return nil, storage.ClientNotFoundError
	}

	return &cl, nil
}

func (c ClientStorage) GetAll(ctx context.Context) ([]*client.Client, error) {
	selectClientsQuery := `SELECT clients.id, clients.name, clients.age FROM clients`

	rows, err := c.pool.Query(ctx, selectClientsQuery)
	if err != nil {
		return nil, err
	}

	var clients []*client.Client
	for rows.Next() {
		var cl client.Client
		err := rows.Scan(&cl.Id, &cl.Name, &cl.Age)
		if err != nil {
			return nil, err
		}
		clients = append(clients, &cl)
	}

	return clients, nil
}

func (c ClientStorage) Add(ctx context.Context, client *client.Client) (int, error) {
	insertClientQuery := `INSERT INTO clients (name, age) VALUES ($1, $2) RETURNING id`

	row := c.pool.QueryRow(ctx, insertClientQuery, client.Name, client.Age)

	var id int
	err := row.Scan(&id)
	if err != nil {
		return -1, err
	}

	return id, nil
}

func (c ClientStorage) Delete(ctx context.Context, id int) error {
	deleteClientQuery := `DELETE FROM clients WHERE id = $1`

	tag, err := c.pool.Exec(ctx, deleteClientQuery, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w. id: %d", storage.ClientNotFoundError, id)
	}

	return nil
}

func NewClientStorage(pool *pgxpool.Pool) *ClientStorage {
	return &ClientStorage{pool: pool}
}
