package repository

import (
	"context"
	"errors"

	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/domain"
)

var (
	ErrNotFound = errors.New("record not found")
)

// UserRepository defines persistence operations for customer data
type UserRepository interface {
	GetUsers(ctx context.Context, limit, offset int) ([]domain.User, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
}

// AccountRepository defines persistence operations for bank accounts
type AccountRepository interface {
	GetAccountByID(ctx context.Context, id string) (*domain.Account, error)
	GetAccountsByOwnerID(ctx context.Context, ownerID string) ([]domain.Account, error)
}

// Repository combines domain repositories and connection lifecycle
type Repository interface {
	UserRepository
	AccountRepository
	Ping(ctx context.Context) error
	Close() error
}
