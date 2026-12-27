package service_test

import (
	"context"
	"tg-reminder/internal/domain"
	"time"
)

type fakeUserRepo struct {
	user          *domain.User // какого пользователя вернуть
	err           error        // какую ошибку вернуть
	gotTgID       int64        // сюда метод запишет, с каким tgID его вызвали
	createdUser   *domain.User
	createErr     error
	calledGetUser bool
}

type fakeReminderRepo struct {
	reminders        []domain.Reminder // список событий у возвращенного пользователя
	err              error             // какую ошибку вернуть
	gotUserID        int64             // сюда метод запишет, с каким userID его вызвали
	gotLimit         int
	calledList       bool
	calledCreate     bool
	createdReminder  *domain.Reminder
	calledDelete     bool
	gotDeleteUserID  int64
	deletedText      string
	deleteReminderID int64
	deleteErr        error
	updatedReminder  *domain.Reminder
	calledUpdate     bool
	updateErr        error
}

type fakeDueStore struct {
	reminders  []domain.DueReminder
	listErr    error
	gotNow     time.Time
	calledList bool
	markedIDs  []int64
	markErr    map[int64]error
	limit      int
}

type fakeSender struct {
	sentMessages []sentMessage
	sendErr      map[int64]error
}

type sentMessage struct {
	chatID int64
	text   string
}

func (f *fakeDueStore) ListDue(ctx context.Context, now time.Time, limit int) ([]domain.DueReminder, error) {
	f.calledList = true
	f.limit = limit
	f.gotNow = now
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.reminders, nil
}

func (f *fakeDueStore) MarkSent(ctx context.Context, reminderID int64) error {
	f.markedIDs = append(f.markedIDs, reminderID)
	return f.markErr[reminderID]
}

func (f *fakeSender) SendText(chatID int64, text string) error {
	if err := f.sendErr[chatID]; err != nil {
		return err
	}
	f.sentMessages = append(f.sentMessages, sentMessage{
		chatID: chatID,
		text:   text,
	})

	return nil
}

func (f *fakeUserRepo) GetUserByTgID(ctx context.Context, tgID int64) (*domain.User, error) {
	f.calledGetUser = true
	f.gotTgID = tgID
	return f.user, f.err
}

func (f *fakeUserRepo) Create(ctx context.Context, user *domain.User) error {
	f.createdUser = user
	return f.createErr
}

func (f *fakeReminderRepo) Update(ctx context.Context, rem *domain.Reminder) error {
	f.calledUpdate = true
	f.updatedReminder = rem
	return f.updateErr
}

func (f *fakeReminderRepo) Delete(ctx context.Context, userID, reminderID int64) (string, error) {
	f.calledDelete = true
	f.gotDeleteUserID = userID
	f.deleteReminderID = reminderID
	return f.deletedText, f.deleteErr
}

func (f *fakeReminderRepo) ListUpcoming(ctx context.Context, userID int64, limit int) ([]domain.Reminder, error) {
	f.calledList = true
	f.gotUserID = userID
	f.gotLimit = limit
	return f.reminders, f.err
}

func (f *fakeReminderRepo) Create(ctx context.Context, rem *domain.Reminder) error {
	f.calledCreate = true
	f.createdReminder = rem
	return f.err
}
