package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jacoby3210/ToDo-App/internal/core/domain"
	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
)

func (r *TasksRepository) PatchTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	UPDATE todoapp.tasks
	SET title = $1,
	    description = $2,
	    completed = $3,
	    completed_at = $4,
	    version = version + 1
	WHERE id = $5 AND version = $6
	RETURNING id, version, title, description, completed, created_at, completed_at, author_user_id
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Completed, task.CompletedAt, task.ID, task.Version)
	var updated TaskModel
	if err := row.Scan(
		&updated.ID,
		&updated.Version,
		&updated.Title,
		&updated.Description,
		&updated.Completed,
		&updated.CreatedAt,
		&updated.CompletedAt,
		&updated.AuthorUserID,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, fmt.Errorf("task with id %s was concurrently modified or deleted: %w", task.ID, core_errors.ErrConflict)
		}
		return domain.Task{}, fmt.Errorf("scan updated task: %w", err)
	}

	taskDomain := taskDomainFromModel(updated)
	return taskDomain, nil
}
