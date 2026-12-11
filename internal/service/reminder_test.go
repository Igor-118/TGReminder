package service_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"tg-reminder/internal/domain"
	"tg-reminder/internal/service"
	"time"
)

func gotFutureTime(t *testing.T) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	return time.Now().
		In(loc).
		Add(24 * time.Hour).
		Truncate(time.Minute)
}

func gotPastTime(t *testing.T) time.Time {
	t.Helper()

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	return time.Now().
		In(loc).
		Add(-24 * time.Hour).
		Truncate(time.Minute)
}

func TestReminderService_Edit(t *testing.T) {
	future := gotFutureTime(t)
	past := gotPastTime(t)
	tests := []struct {
		name           string
		inputUser      *fakeUserRepo
		inputReminder  *fakeReminderRepo
		tgID           int64
		args           string
		wantUserID     int64
		wantReminderID int64
		calledUpdate   bool
		calledGetUser  bool
		wantText       string
		wantTime       time.Time
		want           string
	}{
		{
			name: "заметка успешно изменена",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:  &fakeReminderRepo{},
			tgID:           50,
			args:           "15 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			wantText:       "I pooped on the table, la, la-la",
			wantTime:       future,
			wantUserID:     100,
			wantReminderID: 15,
			calledUpdate:   true,
			calledGetUser:  true,
			want: fmt.Sprintf(
				"Отредактировал #15: I pooped on the table, la, la-la — %s",
				future.Format("02.01.2006 15:04"),
			),
		},
		{
			name: "дата в прошлом",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15 " + past.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			calledUpdate:  false,
			calledGetUser: true,
			want:          "Это время уже прошло",
		},
		{
			name: "неправильный часовой пояс",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Mars/Olympus",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15 " + future.Format("02.01.2006 15:04") + " I pooped on the table",
			calledUpdate:  false,
			calledGetUser: true,
			want:          "Что-то пошло не так, попробуй позже",
		},
		{
			name: "неправильный формат",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15",
			calledUpdate:  false,
			calledGetUser: false,
			want:          "Неверный формат. Используй: /edit 42 ДД.ММ.ГГГГ ЧЧ:ММ текст",
		},
		{
			name: "отрицательное число",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "-999 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			calledUpdate:  false,
			calledGetUser: false,
			want:          "Неверный номер напоминания",
		},
		{
			name: "нулевой ID",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "0 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			calledUpdate:  false,
			calledGetUser: false,
			want:          "Неверный номер напоминания",
		},
		{
			name: "пользователя нет",
			inputUser: &fakeUserRepo{
				err: domain.ErrNotFound,
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			calledUpdate:  false,
			calledGetUser: true,
			want:          "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "Напоминание не найдено",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				updateErr: domain.ErrNotFound,
			},
			tgID:           50,
			args:           "15 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			wantText:       "I pooped on the table, la, la-la",
			wantTime:       future,
			wantUserID:     100,
			wantReminderID: 15,
			calledUpdate:   true,
			calledGetUser:  true,
			want:           "Напоминание #15 не найдено",
		},
		{
			name: "Ошибка обновления",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				updateErr: errors.New("ошибка базы данных"),
			},
			tgID:           50,
			args:           "15 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			wantText:       "I pooped on the table, la, la-la",
			wantTime:       future,
			wantUserID:     100,
			wantReminderID: 15,
			calledUpdate:   true,
			calledGetUser:  true,
			want:           "Что-то пошло не так, попробуй позже",
		},
		{
			name: "Ошибка обёрнута",
			inputUser: &fakeUserRepo{
				err: fmt.Errorf("get user: %w", domain.ErrNotFound),
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15 " + future.Format("02.01.2006 15:04") + " I pooped on the table, la, la-la",
			calledUpdate:  false,
			calledGetUser: true,
			want:          "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "Без описания",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15 " + future.Format("02.01.2006 15:04"),
			calledUpdate:  false,
			calledGetUser: true,
			want:          "Пустой текст в напоминании",
		},
		{
			name: "неправильная дата",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			args:          "15 99.99.2027 15:00 I pooped on the table",
			calledUpdate:  false,
			calledGetUser: true,
			want:          "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reminderService := service.NewReminderService(tt.inputUser, tt.inputReminder)
			got := reminderService.Edit(ctx, tt.tgID, tt.args)
			if tt.calledGetUser && tt.inputUser.gotTgID != tt.tgID {
				t.Errorf(
					"GetUserByTgID() получил ID %d, ожидали %d",
					tt.inputUser.gotTgID,
					tt.tgID,
				)
			}
			if tt.inputUser.calledGetUser != tt.calledGetUser {
				t.Errorf(
					"GetUserByTgID() called = %v, ожидали %v",
					tt.inputUser.calledGetUser,
					tt.calledGetUser,
				)
			}
			if tt.inputReminder.calledUpdate != tt.calledUpdate {
				t.Errorf(
					"Update() called = %v, ожидали %v",
					tt.inputReminder.calledUpdate,
					tt.calledUpdate,
				)
			}

			if tt.calledUpdate {
				gotReminder := tt.inputReminder.updatedReminder

				if gotReminder == nil {
					t.Fatal("Update() получил nil вместо напоминания")
				}

				if gotReminder.ID != tt.wantReminderID {
					t.Errorf("Update() получил ID %d, ожидали %d",
						gotReminder.ID, tt.wantReminderID)
				}

				if gotReminder.UserID != tt.wantUserID {
					t.Errorf("Update() получил userID %d, ожидали %d",
						gotReminder.UserID, tt.wantUserID)
				}
				if gotReminder.Text != tt.wantText {
					t.Errorf("Update() получил Text %q, ожидали %q",
						gotReminder.Text, tt.wantText)
				}
				if !gotReminder.RemindAt.Equal(tt.wantTime) {
					t.Errorf("Update() получил RemindAt %v, ожидали %v",
						gotReminder.RemindAt, tt.wantTime)
				}
			}

			if got.Text != tt.want {
				t.Errorf(
					"Edit() вернул Text = %q, ожидали %q",
					got.Text, tt.want,
				)
			}

		})
	}
}

func TestReminderService_Delete(t *testing.T) {
	tests := []struct {
		name           string
		inputUser      *fakeUserRepo
		inputReminder  *fakeReminderRepo
		tgID           int64
		args           string
		wantUserID     int64
		wantReminderID int64
		calledDelete   bool
		want           string
		calledGetUser  bool
	}{
		{
			name: "заметка успешно удалена",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				deletedText: "I'd stab my anus with a fork — 12.12.2026 15:00",
			},
			tgID:           50,
			calledGetUser:  true,
			args:           "15",
			wantUserID:     100,
			calledDelete:   true,
			wantReminderID: 15,
			want:           "Удалил #15:" + " I'd stab my anus with a fork — 12.12.2026 15:00",
		},
		{
			name: "неправильный формат",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			calledGetUser: false,
			args:          "молоко",
			calledDelete:  false,
			want:          "Не понял. Пиши так: /delete 42, номер смотри в /list",
		},
		{
			name: "отрицательное число",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			calledGetUser: false,
			args:          "-42",
			calledDelete:  false,
			want:          "Не понял. Пиши так: /delete 42, номер смотри в /list",
		},
		{
			name:          "нулевой ID",
			inputUser:     &fakeUserRepo{},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			calledGetUser: false,
			args:          "0",
			calledDelete:  false,
			want:          "Не понял. Пиши так: /delete 42, номер смотри в /list",
		},
		{
			name: "пользователя нет",
			inputUser: &fakeUserRepo{
				err: domain.ErrNotFound,
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          50,
			calledGetUser: true,
			args:          "15",
			calledDelete:  false,
			want:          "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "Напоминание не найдено",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				deleteErr: domain.ErrNotFound,
			},
			tgID:           50,
			calledGetUser:  true,
			args:           "15",
			wantUserID:     100,
			calledDelete:   true,
			wantReminderID: 15,
			want:           "Напоминание #15 не найдено",
		},
		{
			name: "Ошибка удаления",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				deleteErr: errors.New("ошибка базы данных"),
			},
			tgID:           50,
			calledGetUser:  true,
			args:           "15",
			wantUserID:     100,
			calledDelete:   true,
			wantReminderID: 15,
			want:           "Что-то пошло не так, попробуй позже",
		},
		{
			name: "ошибка обёрнута",
			inputUser: &fakeUserRepo{
				err: fmt.Errorf("get user: %w", domain.ErrNotFound),
			},
			inputReminder: &fakeReminderRepo{},
			calledGetUser: true,
			tgID:          50,
			args:          "15",
			calledDelete:  false,
			want:          "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "Без описания",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				deletedText: "",
			},
			tgID:           50,
			calledGetUser:  true,
			args:           "15",
			wantUserID:     100,
			calledDelete:   true,
			wantReminderID: 15,
			want:           "Удалил #15: Без описания",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reminderService := service.NewReminderService(tt.inputUser, tt.inputReminder)
			got := reminderService.Delete(ctx, tt.tgID, tt.args)
			if tt.calledGetUser && tt.inputUser.gotTgID != tt.tgID {
				t.Errorf(
					"GetUserByTgID() получил ID %d, ожидали %d",
					tt.inputUser.gotTgID,
					tt.tgID,
				)
			}

			if tt.inputReminder.calledDelete != tt.calledDelete {
				t.Errorf(
					"Delete() called = %v, ожидали %v",
					tt.inputReminder.calledDelete,
					tt.calledDelete,
				)
			}

			if tt.calledDelete {
				if tt.inputReminder.gotDeleteUserID != tt.wantUserID {
					t.Errorf(
						"Delete() получил userID %d, ожидали %d",
						tt.inputReminder.gotDeleteUserID,
						tt.wantUserID,
					)
				}

				if tt.inputReminder.deleteReminderID != tt.wantReminderID {
					t.Errorf(
						"Delete() получил reminderID %d, ожидали %d",
						tt.inputReminder.deleteReminderID,
						tt.wantReminderID,
					)
				}
			}

			if got.Text != tt.want {
				t.Errorf(
					"Delete().Text = %q, ожидали %q",
					got.Text, tt.want,
				)
			}

		})
	}
}

func TestReminderService_Add(t *testing.T) {
	future := gotFutureTime(t)
	past := gotPastTime(t)

	tests := []struct {
		name               string
		inputUser          *fakeUserRepo
		inputReminder      *fakeReminderRepo
		tgID               int64
		wantUserID         int64
		wantReminderCalled bool
		wantReminderText   string
		wantRemindAt       time.Time
		args               string
		want               string
	}{
		{
			name: "успешно добавлено",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               50,
			wantUserID:         100,
			wantReminderCalled: true,
			wantReminderText:   "Сходить в магазин",
			wantRemindAt:       future,
			args:               future.Format("02.01.2006 15:04") + " Сходить в магазин",
			want: "Напомню " +
				future.Format("02.01.2006 в 15:04") +
				": Сходить в магазин",
		},
		{
			name: "пустой текст в напоминании",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               51,
			wantReminderCalled: false,
			args:               future.Format("02.01.2006 15:04"),
			want:               "Пустой текст в напоминании",
		},
		{
			name: "пользователя нет",
			inputUser: &fakeUserRepo{
				user: nil,
				err:  domain.ErrNotFound,
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          52,
			want:          "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "ошибка обёрнута",
			inputUser: &fakeUserRepo{
				err: fmt.Errorf("get user: %w", domain.ErrNotFound),
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          52,
			want:          "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "ошибка Базы данных",
			inputUser: &fakeUserRepo{
				err: errors.New("db down, База данных вниз"),
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          53,
			want:          "Что-то пошло не так, попробуй позже",
		},
		{
			name: "неверный пояс чаовой",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					TimeZone: "Mars/Olympus",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          54,
			want:          "Что-то пошло не так, попробуй позже",
		},
		{
			name: "неверный формат числа",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               51,
			wantReminderCalled: false,
			args:               "32.12.2027 15:00 текст",
			want:               "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
		},
		{
			name: "неверный формат месяца",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               51,
			wantReminderCalled: false,
			args:               "12.121.2027 15:00 текст",
			want:               "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
		},
		{
			name: "неверный формат года",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               51,
			wantReminderCalled: false,
			args:               "12.12.20271 15:00 текст",
			want:               "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
		},
		{
			name: "неверный формат времени",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               51,
			wantReminderCalled: false,
			args:               "12.12.2027 25:00 текст",
			want:               "Неверный формат. Используй: ДД.ММ.ГГГГ ЧЧ:ММ текст",
		},
		{
			name: "дата в прошлом",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder:      &fakeReminderRepo{},
			tgID:               55,
			args:               past.Format("02.01.2006 15:04") + " Сходить в магазин",
			wantReminderCalled: false,
			want:               "Это время уже прошло",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reminderService := service.NewReminderService(tt.inputUser, tt.inputReminder)
			got := reminderService.Add(ctx, tt.tgID, tt.args)
			if tt.inputUser.gotTgID != tt.tgID {
				t.Errorf(
					"GetUserByTgID() получил ID %d, ожидали %d",
					tt.inputUser.gotTgID,
					tt.tgID,
				)
			}

			if tt.inputReminder.calledCreate != tt.wantReminderCalled {
				t.Errorf(
					"Create() called = %v, ожидали %v",
					tt.inputReminder.calledCreate,
					tt.wantReminderCalled,
				)
			}

			if tt.wantReminderCalled {
				if tt.inputReminder.createdReminder == nil {
					t.Fatal("Create() не сохранил переданный Reminder")
				}
				gotReminder := tt.inputReminder.createdReminder

				if gotReminder.UserID != tt.wantUserID {
					t.Errorf(
						"Create() получил userID %d, ожидали %d",
						gotReminder.UserID,
						tt.wantUserID,
					)
				}

				if gotReminder.Text != tt.wantReminderText {
					t.Errorf(
						"Create() получил text %q, ожидали %q",
						gotReminder.Text,
						tt.wantReminderText,
					)
				}

				if !gotReminder.RemindAt.Equal(tt.wantRemindAt) {
					t.Errorf(
						"Create() получил RemindAt %v, ожидали %v",
						gotReminder.RemindAt,
						tt.wantRemindAt,
					)
				}
			}

			if got.Text != tt.want {
				t.Errorf(
					"Add().Text = %q, ожидали наличие %q",
					got.Text, tt.want,
				)
			}

		})
	}
}

func TestReminderService_List(t *testing.T) {
	tests := []struct {
		name               string
		inputUser          *fakeUserRepo
		inputReminder      *fakeReminderRepo
		tgID               int64
		wantUserID         int64
		wantReminderCalled bool
		want               []string
	}{
		{
			name: "успешное получение списка дел",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					Name:     "Бурмалда",
					Age:      228,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				reminders: []domain.Reminder{
					{
						ID:       42,
						Text:     "#42 Сходить в магазин",
						RemindAt: time.Date(2026, 11, 1, 15, 0, 0, 0, time.UTC),
					},
					{
						ID:       57,
						Text:     "#57 вернуться с магазина",
						RemindAt: time.Date(2026, 11, 2, 16, 0, 0, 0, time.UTC),
					},
				},
			},
			tgID:               50,
			wantUserID:         100,
			wantReminderCalled: true,
			want: []string{"#42 Сходить в магазин — 01.11.2026 18:00",
				"#57 вернуться с магазина — 02.11.2026 19:00",
				"Удалить: /delete <номер>"},
		},
		{
			name: "пользователя нет",
			inputUser: &fakeUserRepo{
				user: nil,
				err:  domain.ErrNotFound,
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          51,
			want:          []string{"Сначала зарегистрируйся — напиши /start"},
		},
		{
			name: "ошибка обёрнута",
			inputUser: &fakeUserRepo{
				err: fmt.Errorf("get user: %w", domain.ErrNotFound),
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          52,
			want:          []string{"Сначала зарегистрируйся — напиши /start"},
		},
		{
			name: "ошибка Базы данных",
			inputUser: &fakeUserRepo{
				err: errors.New("db down, База данных вниз"),
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          53,
			want:          []string{"Что-то пошло не так, попробуй позже"},
		},
		{
			name: "неверный пояс чаовой",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					TimeZone: "Mars/Olympus",
				},
			},
			inputReminder: &fakeReminderRepo{},
			tgID:          54,
			want:          []string{"Что-то пошло не так, попробуй позже"},
		},
		{
			name: "ошибка с листом напоминаний",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				err: errors.New("db down"),
			},
			tgID:               55,
			wantUserID:         100,
			wantReminderCalled: true,
			want:               []string{"Что-то пошло не так, попробуй позже"},
		},
		{
			name: "пустой список напоминаний",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				reminders: []domain.Reminder{},
			},
			tgID:               56,
			wantUserID:         100,
			wantReminderCalled: true,
			want: []string{
				"У тебя нет предстоящих напоминаний",
			},
		},
		{
			name: "напоминание без описания",
			inputUser: &fakeUserRepo{
				user: &domain.User{
					ID:       100,
					TimeZone: "Europe/Moscow",
				},
			},
			inputReminder: &fakeReminderRepo{
				reminders: []domain.Reminder{
					{
						ID:       43,
						Text:     "",
						RemindAt: time.Date(2026, 11, 3, 15, 0, 0, 0, time.UTC),
					},
				},
			},
			tgID:               57,
			wantUserID:         100,
			wantReminderCalled: true,
			want: []string{"#43. Без описания — 03.11.2026 18:00",
				"Удалить: /delete <номер>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reminderService := service.NewReminderService(tt.inputUser, tt.inputReminder)
			got := reminderService.List(ctx, tt.tgID)
			if tt.inputUser.gotTgID != tt.tgID {
				t.Errorf(
					"GetUserByTgID() получил ID %d, ожидали %d",
					tt.inputUser.gotTgID,
					tt.tgID,
				)
			}

			// Проверяем, вызывался ли репозиторий напоминаний.
			if tt.inputReminder.calledList != tt.wantReminderCalled {
				t.Errorf(
					"ListUpcoming() вызван: %v, ожидали: %v",
					tt.inputReminder.calledList,
					tt.wantReminderCalled,
				)
			}

			// Если репозиторий напоминаний должен был вызваться,
			// проверяем переданный внутренний ID пользователя.
			if tt.wantReminderCalled {
				if tt.inputReminder.gotUserID != tt.wantUserID {
					t.Errorf(
						"ListUpcoming() получил ID %d, ожидали %d",
						tt.inputReminder.gotUserID,
						tt.wantUserID,
					)
				}

				if tt.inputReminder.gotLimit != 20 {
					t.Errorf(
						"ListUpcoming() получил limit %d, ожидали 20",
						tt.inputReminder.gotLimit,
					)
				}
			}

			// Проверяем текст ответа.
			for _, expected := range tt.want {
				if !strings.Contains(got.Text, expected) {
					t.Errorf(
						"List().Text = %q, ожидали наличие %q",
						got.Text, expected,
					)
				}
			}
		})
	}
}
