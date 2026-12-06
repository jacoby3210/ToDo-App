package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/jacoby3210/ToDo-App/internal/core/domain"
	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskID uuid.UUID) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	SELECT id, version, title, description, completed, created_at, completed_at, author_user_id
	FROM todoapp.tasks
	WHERE id = $1
	`

	var task TaskModel
	err := r.pool.QueryRow(ctx, query, taskID).Scan(
		&task.ID,
		&task.Version,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.CompletedAt,
		&task.AuthorUserID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, fmt.Errorf(
				"task with id %s not found: %w",
				taskID,
				core_errors.ErrNotFound,
			)
		}
		return domain.Task{}, fmt.Errorf("scan task row: %w", err)
	}

	taskDomain := taskDomainFromModel(task)

	return taskDomain, nil
}
