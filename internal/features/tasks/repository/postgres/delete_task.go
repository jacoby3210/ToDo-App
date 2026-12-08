package tasks_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
)

func (r *TasksRepository) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	DELETE FROM todoapp.tasks
	WHERE id = $1
	`

	tag, err := r.pool.Exec(ctx, query, taskID)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf(
			"task with id %s not found: %w", 
			taskID, 
			core_errors.ErrNotFound,
		)
	}
	return nil
}
