package tasks_postgres_repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jacoby3210/ToDo-App/internal/core/domain"
)

type TaskModel struct {
	ID           uuid.UUID  `db:"id"`
	Version      int64      `db:"version"`
	Title        string     `db:"title"`
	Description  *string    `db:"description"`
	Completed    bool       `db:"completed"`
	CreatedAt    time.Time  `db:"created_at"`
	CompletedAt  *time.Time `db:"completed_at"`
	AuthorUserID uuid.UUID  `db:"author_user_id"`
}

func taskDomainsFromModels(taskModels []TaskModel) []domain.Task {
	domains := make([]domain.Task, len(taskModels))
	for i, taskModel := range taskModels {
		domains[i] = taskDomainFromModel(taskModel)
	}
	return domains
}

func taskDomainFromModel(taskModel TaskModel) domain.Task {
	return domain.NewTask(
		taskModel.ID,
		taskModel.Version,
		taskModel.Title,
		taskModel.Description,
		taskModel.Completed,
		taskModel.CreatedAt,
		taskModel.CompletedAt,
		taskModel.AuthorUserID,
	)
}
