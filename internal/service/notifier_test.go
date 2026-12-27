package service_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"tg-reminder/internal/domain"
	"tg-reminder/internal/service"
	"time"
)

func TestNotifier_SendDue(t *testing.T) {
	testNow := time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name          string
		inputDueStore *fakeDueStore
		inputSender   *fakeSender
		now           time.Time
		wantMessages  []sentMessage
		wantMarkedIDs []int64
	}{
		{
			name: "Отправлять нечего",
			inputDueStore: &fakeDueStore{
				reminders: []domain.DueReminder{},
			},
			inputSender: &fakeSender{},
			now:         testNow,
		},
		{
			name: "Два напоминания",
			inputDueStore: &fakeDueStore{
				reminders: []domain.DueReminder{
					{
						ID:   101,
						TgID: 5001,
						Text: "Купить молоко",
					},
					{
						ID:   102,
						TgID: 5002,
						Text: "Позвонить домой",
					},
				},
			},
			inputSender: &fakeSender{},
			now:         testNow,
			wantMessages: []sentMessage{
				{
					chatID: 5001,
					text:   "Напоминаю: Купить молоко",
				},
				{
					chatID: 5002,
					text:   "Напоминаю: Позвонить домой",
				},
			},

			wantMarkedIDs: []int64{101, 102},
		},
		{
			name: "Пустое описание",
			inputDueStore: &fakeDueStore{
				reminders: []domain.DueReminder{
					{
						ID:   104,
						TgID: 322,
						Text: "",
					},
				},
			},
			inputSender: &fakeSender{},
			now:         testNow,
			wantMessages: []sentMessage{
				{
					chatID: 322,
					text:   "Напоминаю: без описания",
				},
			},
			wantMarkedIDs: []int64{104},
		},
		{
			name: "Отправка первого напоминания упала",
			inputDueStore: &fakeDueStore{
				reminders: []domain.DueReminder{
					{
						ID:   106,
						TgID: 5006,
						Text: "Купить молоко",
					},
					{
						ID:   107,
						TgID: 5007,
						Text: "Позвонить домой",
					},
				},
			},
			inputSender: &fakeSender{
				sendErr: map[int64]error{
					5006: errors.New("telegram unavailable"),
				},
			},
			now: testNow,
			wantMessages: []sentMessage{
				{
					chatID: 5007,
					text:   "Напоминаю: Позвонить домой",
				},
			},
			wantMarkedIDs: []int64{107},
		},
		{
			name: "MarkSent упал",
			inputDueStore: &fakeDueStore{
				reminders: []domain.DueReminder{
					{
						ID:   108,
						TgID: 5008,
						Text: "Купить молоко",
					},
					{
						ID:   109,
						TgID: 5009,
						Text: "Позвонить домой",
					},
				},
				markErr: map[int64]error{
					108: errors.New("database unavailable"),
				},
			},
			inputSender: &fakeSender{},
			now:         testNow,
			wantMessages: []sentMessage{
				{
					chatID: 5008,
					text:   "Напоминаю: Купить молоко",
				},
				{
					chatID: 5009,
					text:   "Напоминаю: Позвонить домой",
				},
			},
			wantMarkedIDs: []int64{108, 109},
		},
		{
			name: "ListDue упал",
			inputDueStore: &fakeDueStore{
				reminders: []domain.DueReminder{
					{
						ID:   101,
						TgID: 5001,
						Text: "Купить молоко",
					},
					{
						ID:   102,
						TgID: 5002,
						Text: "Позвонить домой",
					},
				},
				listErr: errors.New("database unavailable"),
			},
			inputSender:   &fakeSender{},
			now:           testNow,
			wantMessages:  nil,
			wantMarkedIDs: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			notifier := service.NewNotifier(tt.inputDueStore, tt.inputSender)
			notifier.SendDue(ctx, tt.now)
			if !reflect.DeepEqual(tt.inputSender.sentMessages, tt.wantMessages) {
				t.Errorf(
					"sentMessages = %v, want %v",
					tt.inputSender.sentMessages,
					tt.wantMessages,
				)
			}
			if !reflect.DeepEqual(tt.inputDueStore.markedIDs, tt.wantMarkedIDs) {
				t.Errorf(
					"ID = %v, want %v",
					tt.inputDueStore.markedIDs,
					tt.wantMarkedIDs,
				)
			}
			if !tt.inputDueStore.calledList {
				t.Errorf(
					"calledList = %v, want %v",
					tt.inputDueStore.calledList,
					true,
				)
			}
			if !tt.inputDueStore.gotNow.Equal(tt.now) {
				t.Errorf(
					"Time = %v, want %v",
					tt.inputDueStore.gotNow,
					tt.now,
				)
			}
			if tt.inputDueStore.limit != 100 {
				t.Errorf("limit = %v, want %v", tt.inputDueStore.limit, 100)
			}
		})
	}
}
