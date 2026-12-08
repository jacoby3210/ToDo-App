package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jacoby3210/ToDo-App/internal/core/domain"
)

func (s *TasksService) PatchTask(
	ctx context.Context, 
	taskID uuid.UUID, 
	patch domain.TaskPatch,
) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task for patch: %w", err)
	}
	if err := task.ApplyPatch(patch); err != nil {
		return domain.Task{}, fmt.Errorf("apply task patch: %w", err)
	}

	patchedTask, err := s.tasksRepository.PatchTask(ctx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("patch task: %w", err)
	}
	return patchedTask, nil
}
 