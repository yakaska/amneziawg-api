package storage

import (
	"amneziawg-api/internal/client"
	"context"
	"errors"
)

var ClientNotFoundError = errors.New("client not found")

type ClientStorage interface {
	Get(ctx context.Context, id int) (*client.Client, error)
	GetAll(ctx context.Context) ([]*client.Client, error)
	Add(ctx context.Context, client *client.Client) (int, error)
	Delete(ctx context.Context, id int) error
}
