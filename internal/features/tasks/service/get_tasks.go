package tasks_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/jacoby3210/ToDo-App/internal/core/domain"
	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
)

func (s *TasksService) GetTasks(
	ctx context.Context,
	userID *uuid.UUID,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	const (
		maxLimit  = 100
		maxOffset = 10_000
	)

	if limit == nil {
		defaultLimit := maxLimit
		limit = &defaultLimit
	}
	if *limit < 0 || *limit > maxLimit {
		return nil, fmt.Errorf(
			"limit must be between 0 and %d: %w",
			maxLimit,
			core_errors.ErrInvalidArgument,
		)
	}
	if offset != nil && (*offset < 0 || *offset > maxOffset) {
		return nil, fmt.Errorf(
			"offset must be between 0 and %d: %w",
			maxOffset,
			core_errors.ErrInvalidArgument,
		)
	}

	tasks, err := s.tasksRepository.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get tasks from repository: %w", err)
	}

	return tasks, nil
}
