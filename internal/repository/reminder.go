package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tg-reminder/internal/domain"
	"time"
)

type ReminderRepository struct {
	pool *pgxpool.Pool
}

func NewReminderRepository(pool *pgxpool.Pool) *ReminderRepository {
	return &ReminderRepository{pool: pool}
}

func (r *ReminderRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]domain.DueReminder, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT  r.dateid, u.tg_id, coalesce(r.description, '')
        FROM reminders r
		JOIN users u ON u.id = r.user_id
        WHERE r.sent_at IS NULL
          AND r.time_announce <= $1
        ORDER BY r.time_announce ASC
        LIMIT $2
    `, now, limit)
	if err != nil {
		return nil, fmt.Errorf("list due reminders: %w", err)
	}
	defer rows.Close()
	reminders := make([]domain.DueReminder, 0)

	for rows.Next() {
		var reminder domain.DueReminder

		err := rows.Scan(
			&reminder.ID,
			&reminder.TgID,
			&reminder.Text,
		)
		if err != nil {
			return nil, fmt.Errorf("scan due reminder: %w", err)
		}

		reminders = append(reminders, reminder)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due reminders: %w", err)
	}

	return reminders, nil
}

func (r *ReminderRepository) MarkSent(ctx context.Context, reminderID int64) error {
	_, err := r.pool.Exec(ctx, `
        UPDATE reminders
        SET sent_at = NOW()
        WHERE dateid = $1
    `, reminderID)
	if err != nil {
		return fmt.Errorf("mark reminder as sent: %w", err)
	}

	return nil
}

func (r *ReminderRepository) Update(ctx context.Context, rem *domain.Reminder) error {
	tag, err := r.pool.Exec(ctx, `
        UPDATE reminders SET description = $1, time_announce = $2, sent_at = NULL
		WHERE dateid = $3 AND user_id = $4
    `, rem.Text, rem.RemindAt, rem.ID, rem.UserID)
	if err != nil {
		return fmt.Errorf("update reminder: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ReminderRepository) Delete(ctx context.Context, userID,
	reminderID int64) (string, error) {
	var description string
	err := r.pool.QueryRow(ctx, `
        DELETE FROM reminders
		WHERE dateid = $1 AND user_id = $2 
		RETURNING coalesce(description, '')
    `, reminderID, userID).Scan(&description)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("delete remind: %w", err)
	}
	return description, nil
}

func (r *ReminderRepository) Create(ctx context.Context, rem *domain.Reminder) error {
	_, err := r.pool.Exec(ctx, `
        INSERT INTO reminders (user_id, description, time_announce)
		VALUES ($1, $2, $3)
    `, rem.UserID, rem.Text, rem.RemindAt)
	if err != nil {
		return fmt.Errorf("create reminder: %w", err)
	}
	return nil
}

func (r *ReminderRepository) ListUpcoming(ctx context.Context, userID int64,
	limit int) ([]domain.Reminder, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT dateid, user_id, coalesce(description, ''), time_announce
        FROM reminders
        WHERE user_id = $1
          AND time_announce > NOW()
        ORDER BY time_announce ASC
        LIMIT $2
    `, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list upcoming reminders: %w", err)
	}
	defer rows.Close()
	reminders := make([]domain.Reminder, 0, limit)
	for rows.Next() {
		var reminder domain.Reminder
		err := rows.Scan(
			&reminder.ID,
			&reminder.UserID,
			&reminder.Text,
			&reminder.RemindAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan reminder: %w", err)
		}
		reminders = append(reminders, reminder)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reminders: %w", err)
	}

	return reminders, nil
}
