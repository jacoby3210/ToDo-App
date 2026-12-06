ALTER TABLE todoapp.tasks
    ADD COLUMN version BIGINT NOT NULL DEFAULT 1,
    ADD COLUMN description VARCHAR(1000) CHECK (char_length(description) BETWEEN 1 AND 1000);
