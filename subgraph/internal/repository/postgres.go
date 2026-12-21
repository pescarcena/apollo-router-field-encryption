package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/domain"
	_ "github.com/lib/pq"
)

// PostgresRepository implements Repository using PostgreSQL
type PostgresRepository struct {
	db     *sql.DB
	logger *slog.Logger
}

// NewPostgresRepository initializes PostgreSQL connection with pooling and retries
func NewPostgresRepository(dbURL string, logger *slog.Logger) (*PostgresRepository, error) {
	if dbURL == "" {
		dbURL = "postgres://demo_app:demo-secure-2024@postgres.apollo-system.svc.cluster.local:5432/demo_banking?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	repo := &PostgresRepository{
		db:     db,
		logger: logger,
	}

	// Retry connection with exponential backoff
	var lastErr error
	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err == nil {
			logger.Info("Connected to PostgreSQL successfully")
			return repo, nil
		}
		lastErr = err
		logger.Warn("Waiting for PostgreSQL database...", "attempt", i+1, "error", err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("connect to postgres after retries: %w", lastErr)
}

// Ping checks the health of the database connection
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

// Close terminates database connections
func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

// GetUsers retrieves a paginated slice of users
func (r *PostgresRepository) GetUsers(ctx context.Context, limit, offset int) ([]domain.User, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	query := `
		SELECT id, first_name || ' ' || last_name, email, ssn, phone, address, 
		       salary::text || ' PEN', COALESCE(department, '')
		FROM users ORDER BY id LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.SSN, &u.Phone, &u.Address, &u.Salary, &u.Department); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

// GetUserByID retrieves a single user by their primary key
func (r *PostgresRepository) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	query := `
		SELECT id, first_name || ' ' || last_name, email, ssn, phone, address,
		       salary::text || ' PEN', COALESCE(department, '')
		FROM users WHERE id = $1
	`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Name, &u.Email, &u.SSN, &u.Phone, &u.Address, &u.Salary, &u.Department,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query user by id: %w", err)
	}
	return &u, nil
}

// GetAccountByID retrieves a bank account by ID
func (r *PostgresRepository) GetAccountByID(ctx context.Context, id string) (*domain.Account, error) {
	query := `
		SELECT id, account_number, balance, currency, account_type, owner_id, status
		FROM accounts WHERE id = $1
	`

	var a domain.Account
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID, &a.AccountNumber, &a.Balance, &a.Currency, &a.AccountType, &a.OwnerID, &a.Status,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query account by id: %w", err)
	}
	return &a, nil
}

// GetAccountsByOwnerID retrieves all accounts belonging to a user ID
func (r *PostgresRepository) GetAccountsByOwnerID(ctx context.Context, ownerID string) ([]domain.Account, error) {
	query := `
		SELECT id, account_number, balance, currency, account_type, owner_id, status
		FROM accounts WHERE owner_id = $1 ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("query accounts by owner: %w", err)
	}
	defer rows.Close()

	var accounts []domain.Account
	for rows.Next() {
		var a domain.Account
		if err := rows.Scan(&a.ID, &a.AccountNumber, &a.Balance, &a.Currency, &a.AccountType, &a.OwnerID, &a.Status); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, a)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate accounts: %w", err)
	}

	return accounts, nil
}
