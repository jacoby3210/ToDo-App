package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *TasksService) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	if err:=s.tasksRepository.DeleteTask(ctx, taskID); err!=nil {
		return fmt.Errorf("delete task from repository: %w", err)
	}
	return nil
}
