-- The notification log (OD-008, arc42 runtime view): a row is written before
-- a message is sent and marked delivered after. The unique key refuses a
-- second row for the same message, so a crash causes at most one resend.

-- +goose Up
CREATE TABLE notification (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id      text        NOT NULL REFERENCES task (id),
    -- The due time identifies the red period the message is about.
    due_at       timestamptz NOT NULL,
    kind         text        NOT NULL CHECK (kind IN ('overdue', 'reminder')),
    -- The household's local day the message belongs to.
    day          date        NOT NULL,
    created_at   timestamptz NOT NULL,
    delivered_at timestamptz,
    UNIQUE (task_id, due_at, kind, day)
);

-- Found again at start-up, to resend what a crash left undelivered.
CREATE INDEX notification_undelivered_idx ON notification (created_at) WHERE delivered_at IS NULL;

-- +goose Down
DROP TABLE notification;
