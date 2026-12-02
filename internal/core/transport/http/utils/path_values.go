package core_http_utils

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
)

// GetUUIDPathValue parses a UUID path parameter.
func GetUUIDPathValue(r *http.Request, key string) (uuid.UUID, error) {
	pathValue := r.PathValue(key)
	if pathValue == "" {
		return uuid.Nil, fmt.Errorf(
			"no key=%q in path values: %w",
			key,
			core_errors.ErrInvalidArgument,
		)
	}

	id, err := uuid.Parse(pathValue)
	if err != nil {
		return uuid.Nil, fmt.Errorf(
			"path value=%q by key=%q is not a valid UUID: %v: %w",
			pathValue,
			key,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return id, nil
}
