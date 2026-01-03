package repository

import (
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
)

type AuthServiceRepository struct {
	pool *pgxpool.Pool
}

func NewAuthServiceRepository(pool *pgxpool.Pool) *AuthServiceRepository {
	return &AuthServiceRepository{pool: pool}
}

type Migrator struct {
	repo          *sql.DB
	migrationsDir string
}

func NewMigrator(repo *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{
		repo:          repo,
		migrationsDir: migrationsDir,
	}
}

func (m *Migrator) Up() error {
	err := goose.Up(m.repo, m.migrationsDir)
	if err != nil {
		return err
	}
	return nil
}
