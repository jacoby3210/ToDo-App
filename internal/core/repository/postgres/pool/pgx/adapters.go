package core_postgres_pool_pgx

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	core_postgres_pool "github.com/jacoby3210/ToDo-App/internal/core/repository/postgres/pool"
)

func mapErrors(err error) error {
	if err == nil {
		return nil
	}
	const (
		pgxViolatesForeignKeyErrorCode = "23503"
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_postgres_pool.ErrNoRows
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgxViolatesForeignKeyErrorCode:
			return core_postgres_pool.ErrViolatesForeignKey
		default:
			return fmt.Errorf("%v: %w", err, core_postgres_pool.ErrUnknown)
		}
	}

	return fmt.Errorf("%v: %w", err, core_postgres_pool.ErrUnknown)
}