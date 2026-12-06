package core_postgres_pool

import "errors"

var (
	ErrNoRows = errors.New("no rows in result set")
	ErrPoolClosed = errors.New("connection pool is closed")
	ErrViolatesForeignKey = errors.New("violates foreign key")
	ErrUnknown = errors.New("unknown")
)