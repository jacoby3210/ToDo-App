ALTER TABLE todoapp.tasks
    ADD CONSTRAINT tasks_completion_check CHECK (
        (completed = FALSE AND completed_at IS NULL)
        OR
        (completed = TRUE AND completed_at IS NOT NULL AND completed_at >= created_at)
    );
