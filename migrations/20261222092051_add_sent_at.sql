-- +goose Up
ALTER TABLE reminders
ADD COLUMN sent_at timestamptz;
SELECT 'up SQL query';

-- +goose Down
ALTER TABLE reminders
DROP COLUMN sent_at;
SELECT 'down SQL query';
