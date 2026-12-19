-- The schema of the earlier prototype, re-created as the first migration (AD-017).
-- Durations are stored as whole seconds; instants as timestamptz (UTC).

-- +goose Up
CREATE TABLE task (
    id                       text PRIMARY KEY,
    name                     text   NOT NULL,
    -- Null for calendar tasks, which have no interval (increment 1.4).
    interval_seconds         bigint,
    yellow_threshold_seconds bigint NOT NULL,
    created_at               timestamptz NOT NULL
);

CREATE TABLE completion (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id      text        NOT NULL REFERENCES task (id),
    completed_at timestamptz NOT NULL,
    -- Step 1 stores 'panel' and no 'who' (FR-006).
    source       text        NOT NULL,
    who          text
);

-- The most frequent query: the latest completion of a task.
CREATE INDEX completion_task_id_completed_at_idx ON completion (task_id, completed_at DESC);

-- +goose Down
DROP TABLE completion;
DROP TABLE task;
