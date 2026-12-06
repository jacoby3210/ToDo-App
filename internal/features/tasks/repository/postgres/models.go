package tasks_postgres_repository

import (
	"time"

	"github.com/google/uuid"
)

type TaskModel struct {
	ID           uuid.UUID  `db:"id"`
	Version      int64   		`db:"version"`
	Title        string  		`db:"title"`
	Description  *string 		`db:"description"`
	Completed    bool    		`db:"completed"`
	CreatedAt    time.Time 	`db:"created_at"`
	CompletedAt  *time.Time `db:"completed_at"`
	AuthorUserID int     		`db:"author_user_id"`
}