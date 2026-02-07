package memory

import (
	"amneziawg-api/internal/client"
	"amneziawg-api/internal/storage"
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
)

type InMemoryStorage struct {
	idSequence int
	clients    map[int]*client.Client
	m          sync.Mutex
}

func NewStorage() *InMemoryStorage {
	return &InMemoryStorage{
		clients: make(map[int]*client.Client),
	}
}

func (s *InMemoryStorage) Get(ctx context.Context, id int) (*client.Client, error) {
	s.m.Lock()
	defer s.m.Unlock()

	if user, ok := s.clients[id]; ok {
		return user, nil
	}
	return nil, fmt.Errorf("get client %d: %w", id, storage.ClientNotFoundError)
}

func (s *InMemoryStorage) GetAll(ctx context.Context) ([]*client.Client, error) {
	s.m.Lock()
	defer s.m.Unlock()

	clients := slices.Collect(maps.Values(s.clients))
	if clients == nil {
		return []*client.Client{}, nil
	}
	return clients, nil
}

func (s *InMemoryStorage) Add(ctx context.Context, client *client.Client) (int, error) {
	s.m.Lock()
	defer s.m.Unlock()

	s.idSequence += 1
	client.Id = s.idSequence
	s.clients[s.idSequence] = client
	return client.Id, nil
}

func (s *InMemoryStorage) Delete(ctx context.Context, id int) error {
	s.m.Lock()
	defer s.m.Unlock()

	if _, ok := s.clients[id]; !ok {
		return fmt.Errorf("delete client %d: %w", id, storage.ClientNotFoundError)
	}

	delete(s.clients, id)
	return nil
}
