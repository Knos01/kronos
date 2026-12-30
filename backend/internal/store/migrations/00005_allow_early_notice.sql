-- The early notice of a collection, sent before its due time (OD-037). Its due
-- time falls on its own day, so the unique key already allows only one.

-- +goose Up
ALTER TABLE notification DROP CONSTRAINT notification_kind_check;
ALTER TABLE notification ADD CONSTRAINT notification_kind_check CHECK (kind IN ('overdue', 'reminder', 'early'));

-- +goose Down
-- The earlier schema has no place for early notices.
DELETE FROM notification WHERE kind = 'early';
ALTER TABLE notification DROP CONSTRAINT notification_kind_check;
ALTER TABLE notification ADD CONSTRAINT notification_kind_check CHECK (kind IN ('overdue', 'reminder'));
