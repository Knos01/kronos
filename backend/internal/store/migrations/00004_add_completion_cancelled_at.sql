-- An undone completion is kept and marked, not deleted (FR-021, OD-019).

-- +goose Up
-- Null while the completion is effective.
ALTER TABLE completion ADD COLUMN cancelled_at timestamptz;

-- +goose Down
-- Without the column an undone completion would count again.
DELETE FROM completion WHERE cancelled_at IS NOT NULL;
ALTER TABLE completion DROP COLUMN cancelled_at;
