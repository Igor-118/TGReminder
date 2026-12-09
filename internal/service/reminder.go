package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"tg-reminder/internal/domain"
	"time"
)

type ReminderService struct {
	userRepo     userGetter
	reminderRepo reminderStore // *repository.ReminderRepository
}

type reminderStore interface {
	ListUpcoming(ctx context.Context, userID int64, limit int) ([]domain.Reminder, error)
	Create(ctx context.Context, rem *domain.Reminder) error
	Delete(ctx context.Context, userID, reminderID int64) (string, error)
	Update(ctx context.Context, rem *domain.Reminder) error
}

func NewReminderService(userRepo userGetter, reminderRepo reminderStore,
) *ReminderService {
	return &ReminderService{
		userRepo:     userRepo,
		reminderRepo: reminderRepo,
	}
}

const listLimit = 20

func (s *ReminderService) Edit(ctx context.Context, tgID int64, args string) Reply {
	user, err := s.userRepo.GetUserByTgID(ctx, tgID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Reply{
				Text: "Сначала зарегистрируйся — напиши /start",
			}
		}

		slog.Error("не удалось найти пользователя",
			"tgID", tgID,
			"error", err,
		)
		return errorReply
	}
	loc, err := time.LoadLocation(user.TimeZone)
	if err != nil {
		slog.Error("не удалось получить часовой пояс", "userID", user.ID, "timeZone", user.TimeZone, "error", err)
		return errorReply
	}
	nowInZone := time.Now().In(loc)
	parts := strings.SplitN(strings.TrimSpace(args), " ", 2)
	if len(parts) != 2 {
		return Reply{Text: "Неверный формат. Используй: /edit 42 ДД.ММ.ГГГГ ЧЧ:ММ текст"}
	}

	reminderID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || reminderID <= 0 {
		return Reply{Text: "Неверный номер напоминания"}
	}
	remindAt, text, err := parseReminder(parts[1], nowInZone, loc)
	if err != nil {
		switch {
		case errors.Is(err, errTooLong):
			return Reply{Text: "Текст слишком длинный"}
		case errors.Is(err, errEmptyText):
			return Reply{Text: "Пустой текст в напоминании"}
		case errors.Is(err, errInPast):
			return Reply{Text: "Нельзя создать напоминание в прошлом"}
		case errors.Is(err, errBadFormat):
			return Reply{
				Text: "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
			}
		default:
			slog.Error("не удалось считать строку", "userID", user.ID, "args", args, "error", err)
			return errorReply
		}
	}
	reminder := &domain.Reminder{
		ID:       reminderID,
		UserID:   user.ID,
		Text:     text,
		RemindAt: remindAt,
	}
	err = s.reminderRepo.Update(ctx, reminder)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Reply{
				Text: fmt.Sprintf("Напоминание #%d не найдено", reminderID),
			}
		}
		slog.Error("не удалось изменить напоминание",
			"userID", user.ID,
			"reminderID", reminderID,
			"error", err,
		)
		return errorReply
	}
	return Reply{
		Text: fmt.Sprintf("Отредактировал #%d: %s — %s", reminderID, reminder.Text, remindAt.Format(dateLayout)),
	}
}

func (s *ReminderService) Delete(ctx context.Context, tgID int64, args string) Reply {
	reminderID, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64)
	if err != nil || reminderID <= 0 {
		return Reply{
			Text: "Не понял. Пиши так: /delete 42, номер смотри в /list",
		}
	}

	user, err := s.userRepo.GetUserByTgID(ctx, tgID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Reply{
				Text: "Сначала зарегистрируйся — напиши /start",
			}
		}

		slog.Error("не удалось найти пользователя",
			"tgID", tgID,
			"error", err,
		)
		return errorReply
	}

	description, err := s.reminderRepo.Delete(ctx, user.ID, reminderID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Reply{
				Text: fmt.Sprintf("Напоминание #%d не найдено", reminderID),
			}
		}

		slog.Error("не удалось удалить напоминание",
			"userID", user.ID,
			"reminderID", reminderID,
			"error", err,
		)
		return errorReply
	}

	if description == "" {
		description = "Без описания"
	}
	slog.Info("Напоминание удалено",
		"reminderID", reminderID,
	)

	return Reply{
		Text: fmt.Sprintf("Удалил #%d: %s", reminderID, description),
	}
}

func (s *ReminderService) Add(ctx context.Context, tgID int64, args string) Reply {
	user, err := s.userRepo.GetUserByTgID(ctx, tgID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Reply{Text: "Сначала зарегистрируйся — напиши /start"}
		}
		slog.Error("failed to get user", "tgID", tgID, "error", err)
		return errorReply
	}
	loc, err := time.LoadLocation(user.TimeZone)
	if err != nil {
		slog.Error("не удалось получить часовой пояс", "userID", user.ID, "timeZone", user.TimeZone, "error", err)
		return errorReply
	}
	nowInZone := time.Now().In(loc)
	remindAt, text, err := parseReminder(args, nowInZone, loc)
	if err != nil {
		switch {
		case errors.Is(err, errTooLong):
			return Reply{Text: "Текст слишком длинный"}
		case errors.Is(err, errEmptyText):
			return Reply{Text: "Пустой текст в напоминании"}
		case errors.Is(err, errInPast):
			return Reply{Text: "Нельзя создать напоминание в прошлом"}
		case errors.Is(err, errBadFormat):
			return Reply{
				Text: "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
			}
		default:
			slog.Error("не удалось считать строку", "userID", user.ID, "args", args, "error", err)
			return errorReply
		}
	}
	reminder := &domain.Reminder{
		UserID:   user.ID,
		Text:     text,
		RemindAt: remindAt,
	}
	err = s.reminderRepo.Create(ctx, reminder)
	if err != nil {
		slog.Error("не удалось создать напоминание", "userID", user.ID, "error", err)
		return errorReply
	}
	return Reply{
		Text: fmt.Sprintf("Напомню %s: %s", reminder.RemindAt.Format("02.01.2006 в 15:04"),
			reminder.Text),
	}
}

func (s *ReminderService) List(ctx context.Context, tgID int64) Reply {
	user, err := s.userRepo.GetUserByTgID(ctx, tgID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Reply{Text: "Сначала зарегистрируйся — напиши /start"}
		}

		slog.Error("failed to get user", "tgID", tgID, "error", err)
		return errorReply
	}

	loc, err := time.LoadLocation(user.TimeZone)
	if err != nil {
		slog.Error("не удалось получить часовой пояс", "userID", user.ID, "timeZone", user.TimeZone, "error", err)
		return errorReply
	}

	reminders, err := s.reminderRepo.ListUpcoming(ctx, user.ID, listLimit)
	if err != nil {
		slog.Error("ошибка с листом напоминаний", "userID", user.ID, "error", err)
		return errorReply
	}
	if len(reminders) == 0 {
		return Reply{Text: "У тебя нет предстоящих напоминаний"}
	}

	var builder strings.Builder
	builder.WriteString("Ближайшие напоминания:\n")
	for _, reminder := range reminders {
		remindAt := reminder.RemindAt.In(loc)
		if reminder.Text == "" {
			fmt.Fprintf(&builder, "#%d. Без описания — %s\n", reminder.ID,
				remindAt.Format("02.01.2006 15:04"),
			)
		} else {
			fmt.Fprintf(&builder, "#%d. %s — %s\n", reminder.ID,
				reminder.Text,
				remindAt.Format("02.01.2006 15:04"),
			)
		}
	}
	// Подсказка по удалению
	builder.WriteString("\nУдалить: /delete <номер>")
	return Reply{Text: builder.String()}
}
