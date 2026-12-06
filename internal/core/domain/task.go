package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	core_errors "github.com/jacoby3210/ToDo-App/internal/core/errors"
)

type Task struct {
	ID      uuid.UUID
	Version int64

	Title       string
	Description *string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time

	AuthorUserID uuid.UUID
}

func NewTask(
	id uuid.UUID,
	version int64,
	title string,
	description *string,
	completed bool,
	createdAt time.Time,
	completedAt *time.Time,
	authorUserID uuid.UUID,
) Task {
	return Task{
		ID:           id,
		Version:      version,
		Title:        title,
		Description:  description,
		Completed:    completed,
		CreatedAt:    createdAt,
		CompletedAt:  completedAt,
		AuthorUserID: authorUserID,
	}
}

func NewTaskUninitialized(
	title string,
	description *string,
	authorUserID uuid.UUID,
) Task {
	return Task{
		UninitializedID,
		UninitializedVersion,
		title,
		description,
		false,
		time.Now(),
		nil,
		authorUserID,
	}
}

func (t *Task) Validate() error {
	titleLen := len([]rune(t.Title))
	if titleLen < 1 || titleLen > 100 {
		return fmt.Errorf(
			"invalid 'Title' len: %d: %w",
			titleLen,
			core_errors.ErrInvalidArgument,
		)
	}
	if t.Description != nil {
		descriptionLen := len([]rune(*t.Description))
		if descriptionLen < 1 || descriptionLen > 1000 {
			return fmt.Errorf(
				"invalid 'Description' len: %d: %w",
				descriptionLen,
				core_errors.ErrInvalidArgument,
			)
		}
	}
	if t.Completed {
		if t.CompletedAt == nil {
			return fmt.Errorf(
				"CompletedAt can`t be nil when `Completed` == true: %w",
				core_errors.ErrInvalidArgument,
			)
		}

		if t.CompletedAt.Before(t.CreatedAt) {
			return fmt.Errorf(
				"`CompletedAt` must be after CreatedAt: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	} else {
		if t.CompletedAt != nil {
			return fmt.Errorf(
				"`CompletedAt` must be nil when task is not completed: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}


type TaskPatch struct {
	Title       Nullable[string]
	Description Nullable[string]
	Completed   Nullable[bool]
}


func NewTaskPatch(
	title Nullable[string],
	description Nullable[string],
	completed Nullable[bool],
) TaskPatch {
	return TaskPatch{
		Title: title,
		Description: description,
		Completed: completed,
	}
}

func (p *TaskPatch) Validate() error {
	if !p.Title.Set && !p.Description.Set && !p.Completed.Set {
		return fmt.Errorf("task patch must specify at least one field: %w", core_errors.ErrInvalidArgument)
	}
	
	if p.Title.Set && p.Title.Value == nil {
		return fmt.Errorf("title cannot be null: %w", core_errors.ErrInvalidArgument)
	}
	
	if p.Completed.Set && p.Completed.Value == nil {
		return fmt.Errorf("completed cannot be null: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (t *Task) ApplyPatch(patch TaskPatch) error {
	if err := patch.Validate(); err != nil {
		return err
	}

	tmp := *t
	if patch.Title.Set {
		tmp.Title = *patch.Title.Value
	}
	if patch.Description.Set {
		tmp.Description = patch.Description.Value
	}
	if patch.Completed.Set && *patch.Completed.Value != tmp.Completed {
		tmp.Completed = *patch.Completed.Value
		tmp.CompletedAt = nil
		if tmp.Completed {
			completedAt := time.Now()
			tmp.CompletedAt = &completedAt
		}
	}

	if err := tmp.Validate(); err != nil { return err }

	*t = tmp
	return nil
}