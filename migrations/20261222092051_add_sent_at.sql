-- +goose Up
ALTER TABLE reminders
ADD COLUMN sent_at timestamptz;

-- +goose Down
ALTER TABLE reminders
DROP COLUMN sent_at;
