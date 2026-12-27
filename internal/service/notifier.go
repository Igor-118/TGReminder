package service

import (
	"context"
	"log/slog"
	"tg-reminder/internal/domain"
	"time"
)

const limitNotify = 100

type dueStore interface {
	ListDue(ctx context.Context, now time.Time, limit int) ([]domain.DueReminder, error)
	MarkSent(ctx context.Context, reminderID int64) error
}

type sender interface {
	SendText(chatID int64, text string) error
}

type Notifier struct {
	repo   dueStore
	sender sender
}

func NewNotifier(inputDueStore dueStore, inputSender sender) *Notifier {
	return &Notifier{
		repo:   inputDueStore,
		sender: inputSender,
	}
}

func (n *Notifier) SendDue(ctx context.Context, now time.Time) {
	notifications, err := n.repo.ListDue(ctx, now, limitNotify)
	if err != nil {
		slog.Error("failed to get due reminders", "error", err)
		return
	}
	for _, notification := range notifications {
		text := "Напоминаю: " + notification.Text
		if notification.Text == "" {
			text = "Напоминаю: без описания"
		}

		err := n.sender.SendText(notification.TgID, text)
		if err != nil {
			slog.Error("failed to send reminder",
				"reminderID", notification.ID,
				"tgID", notification.TgID,
				"error", err,
			)
			continue
		}

		err = n.repo.MarkSent(ctx, notification.ID)
		if err != nil {
			slog.Error("failed to mark reminder as sent",
				"reminderID", notification.ID,
				"tgID", notification.TgID,
				"error", err,
			)
			continue
		}

		slog.Info("reminder sent",
			"reminderID", notification.ID,
			"tgID", notification.TgID,
		)
	}
}
