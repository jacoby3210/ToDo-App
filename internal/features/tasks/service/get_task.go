package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jacoby3210/ToDo-App/internal/core/domain"
)

func (s *TasksService) GetTask(ctx context.Context, taskID uuid.UUID) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task from repository: %w", err)
	}
	return task, nil
}
