-- The calendar renewal warnings already sent (FR-060). They belong to a
-- calendar, not to a task, so the notification log cannot hold them. The last
-- valid day identifies the calendar: a new one starts with no warnings sent.

-- +goose Up
CREATE TABLE renewal_notice (
    valid_until date        NOT NULL,
    -- The stage: how many days before valid_until the warning is due.
    days_before integer     NOT NULL CHECK (days_before > 0),
    sent_at     timestamptz NOT NULL,
    PRIMARY KEY (valid_until, days_before)
);

-- +goose Down
DROP TABLE renewal_notice;
