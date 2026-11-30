package service_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"tg-reminder/internal/domain"
	"tg-reminder/internal/service"
)

func prepareRegistration(t *testing.T, step string) (*fakeUserRepo, *service.RegistrationService, int64) {
	t.Helper()

	fake := &fakeUserRepo{
		err: domain.ErrNotFound,
	}

	svc := service.NewRegistrationService(fake)
	tgID := int64(12345)

	reply := svc.Start(context.Background(), tgID)
	if reply.Text != "Привет! Как тебя зовут?" {
		t.Fatalf("unexpected reply: %q", reply.Text)
	}

	if step == "age" || step == "timezone" {
		reply = svc.HandleInput(context.Background(), tgID, "Игорь")
		if reply.Text != "Сколько тебе лет?" {
			t.Fatalf("unexpected reply: %q", reply.Text)
		}
	}

	if step == "timezone" {
		reply = svc.HandleInput(context.Background(), tgID, "25")
		if reply.Text != "Выбери часовой пояс:" {
			t.Fatalf("unexpected reply: %q", reply.Text)
		}
	}

	return fake, svc, tgID
}

func TestRegistrationService_InputErrors(t *testing.T) {
	tests := []struct {
		name  string
		step  string
		input string
		want  string
	}{
		{
			name:  "пустое имя",
			step:  "name",
			input: "",
			want:  "Имя не может быть пустым",
		},
		{
			name:  "слишком длинное имя",
			step:  "name",
			input: strings.Repeat("а", 65),
			want:  "Имя не должно быть длиннее 64 символов",
		},
		{
			name:  "возраст не число",
			step:  "age",
			input: "abc",
			want:  "Возраст должен быть целым числом от 1 до 120",
		},
		{
			name:  "возраст 0",
			step:  "age",
			input: "0",
			want:  "Возраст должен быть целым числом от 1 до 120",
		},
		{
			name:  "возраст 121",
			step:  "age",
			input: "121",
			want:  "Возраст должен быть целым числом от 1 до 120",
		},
		{
			name:  "неизвестный часовой пояс",
			step:  "timezone",
			input: "Europe/Berlin",
			want:  "Выбери часовой пояс из списка",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, svc, tgID := prepareRegistration(t, tt.step)

			reply := svc.HandleInput(context.Background(), tgID, tt.input)

			if reply.Text != tt.want {
				t.Fatalf("unexpected reply: got %q, want %q", reply.Text, tt.want)
			}

			// Проверяем, что состояние не сбросилось.
			switch tt.step {
			case "name":
				reply = svc.HandleInput(context.Background(), tgID, "Игорь")

				if reply.Text != "Сколько тебе лет?" {
					t.Fatalf("unexpected reply after valid name: %q", reply.Text)
				}

			case "age":
				reply = svc.HandleInput(context.Background(), tgID, "25")

				if reply.Text != "Выбери часовой пояс:" {
					t.Fatalf("unexpected reply after valid age: %q", reply.Text)
				}

			case "timezone":
				reply = svc.HandleInput(context.Background(), tgID, "Europe/Moscow")

				if reply.Text != "Регистрация завершена!" {
					t.Fatalf("unexpected reply after valid timezone: %q", reply.Text)
				}
			}

			if tt.step == "timezone" {
				if fake.createdUser == nil {
					t.Fatalf("expected Create to be called")
				}

				if fake.createdUser.Name != "Игорь" {
					t.Fatalf(
						"unexpected name: got %q, want %q",
						fake.createdUser.Name,
						"Игорь",
					)
				}
			}
		})
	}
}

func TestRegistrationService_CreateErrorOnTimezone(t *testing.T) {
	fake := &fakeUserRepo{
		err:         domain.ErrNotFound,
		createError: errors.New("создание пользователя провалилось"),
	}

	svc := service.NewRegistrationService(fake)
	ctx := context.Background()
	tgID := int64(12345)

	reply := svc.Start(ctx, tgID)
	if reply.Text != "Привет! Как тебя зовут?" {
		t.Fatalf("unexpected start reply: %q", reply.Text)
	}

	reply = svc.HandleInput(ctx, tgID, "Игорь")
	if reply.Text != "Сколько тебе лет?" {
		t.Fatalf("unexpected name reply: %q", reply.Text)
	}

	reply = svc.HandleInput(ctx, tgID, "25")
	if reply.Text != "Выбери часовой пояс:" {
		t.Fatalf("unexpected age reply: %q", reply.Text)
	}

	reply = svc.HandleInput(ctx, tgID, "Europe/Moscow")

	if reply.Text != "Что-то пошло не так, попробуй ещё раз" {
		t.Fatalf("unexpected error reply: %q", reply.Text)
	}

	if len(reply.Options) == 0 {
		t.Fatal("timezone options should be returned after Create error")
	}

	fake.createError = nil

	reply = svc.HandleInput(ctx, tgID, "Europe/Moscow")

	if reply.Text != "Регистрация завершена!" {
		t.Fatalf("unexpected success reply: %q", reply.Text)
	}

	if fake.createdUser == nil {
		t.Fatal("user was not created")
	}

	if fake.createdUser.TgID != tgID {
		t.Errorf("unexpected TgID: got %d, want %d", fake.createdUser.TgID, tgID)
	}

	if fake.createdUser.Name != "Игорь" {
		t.Errorf("unexpected name: got %q, want %q", fake.createdUser.Name, "Игорь")
	}

	if fake.createdUser.Age != 25 {
		t.Errorf("unexpected age: got %d, want %d", fake.createdUser.Age, 25)
	}

	if fake.createdUser.TimeZone != "Europe/Moscow" {
		t.Errorf(
			"unexpected timezone: got %q, want %q",
			fake.createdUser.TimeZone,
			"Europe/Moscow",
		)
	}
}

func TestRegistrationService_FullFlow(t *testing.T) {
	fake := &fakeUserRepo{
		err: domain.ErrNotFound,
	}
	service := service.NewRegistrationService(fake)

	tgID := int64(12345)

	reply := service.Start(context.Background(), tgID)
	if reply.Text != "Привет! Как тебя зовут?" {
		t.Fatalf("unexpected reply: %q", reply.Text)
	}

	reply = service.HandleInput(context.Background(), tgID, "Гурбангулы")
	if reply.Text != "Сколько тебе лет?" {
		t.Fatalf("unexpected reply: %q", reply.Text)
	}

	reply = service.HandleInput(context.Background(), tgID, "99")
	if reply.Text != "Выбери часовой пояс:" {
		t.Fatalf("unexpected reply: %q", reply.Text)
	}

	if len(reply.Options) == 0 {
		t.Fatalf("ожидался часовой пояс, получил пустую строку")
	}

	reply = service.HandleInput(context.Background(), tgID, "Europe/Moscow")

	if reply.Text != "Регистрация завершена!" {
		t.Fatalf("unexpected reply: %q", reply.Text)
	}

	if fake.createdUser == nil {
		t.Fatalf("Ожидался вызов Create")
	}

	if fake.createdUser.TgID != tgID {
		t.Fatalf("ожидалось TgID: получили %d, что хотелось %d", fake.createdUser.TgID, tgID)
	}

	if fake.createdUser.Name != "Гурбангулы" {
		t.Fatalf("ожидалось Имя: получили %s, что хотелось %s", fake.createdUser.Name, "Гурбангулы")
	}

	if fake.createdUser.Age != 99 {
		t.Fatalf("ожидался Возраст: получили %d, что хотелось %d", fake.createdUser.Age, 99)
	}

	if fake.createdUser.TimeZone != "Europe/Moscow" {
		t.Fatalf("ожидался Часовой пояс: получили %s, что хотелось %s", fake.createdUser.TimeZone, "Europe/Moscow")
	}
}

func TestRegistrationService_HandleInput(t *testing.T) {
	tests := []struct {
		name  string
		input *fakeUserRepo
		want  string
		tgID  int64
	}{
		{
			name: "приветствие пользователя",
			input: &fakeUserRepo{
				user: &domain.User{
					Name: "Игорь",
				},
				err: nil,
			},
			tgID: 50,
			want: "Привет, Игорь!",
		},
		{
			name: "пользователя нет",
			input: &fakeUserRepo{
				user: &domain.User{},
				err:  domain.ErrNotFound,
			},
			tgID: 51,
			want: "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "ошибка обёрнута",
			input: &fakeUserRepo{
				user: &domain.User{},
				err:  fmt.Errorf("get user: %w", domain.ErrNotFound),
			},
			tgID: 52,
			want: "Сначала зарегистрируйся — напиши /start",
		},
		{
			name: "ошибка Базы Данных",
			input: &fakeUserRepo{
				user: &domain.User{},
				err:  errors.New("db down, База данных вниз"),
			},
			tgID: 53,
			want: "Что-то пошло не так, попробуй позже",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			registration := service.NewRegistrationService(tt.input)
			got := registration.HandleInput(ctx, tt.tgID, "kek")
			if tt.input.gotTgID != tt.tgID {
				t.Errorf(
					"GetUserByTgID() получил ID %d, ожидали %d",
					tt.input.gotTgID,
					tt.tgID,
				)
			}
			if got.Text != tt.want {
				t.Errorf(
					"HandleInput().Text = %q, ожидали %q", got.Text, tt.want,
				)
			}

		})
	}
}

func TestRegistrationService_Start(t *testing.T) {
	tests := []struct {
		name  string
		input *fakeUserRepo
		tgID  int64
		want  string
	}{
		{
			name: "пользователь уже зарегистрирован",
			input: &fakeUserRepo{
				user: &domain.User{Name: "Игорь"},
			},
			tgID: 50,
			want: "Игорь, ты уже зарегистрирован",
		},
		{
			name: "пользователя нет",
			input: &fakeUserRepo{
				err: domain.ErrNotFound,
			},
			tgID: 51,
			want: "Привет! Как тебя зовут?",
		},
		{
			name: "ошибка обёрнута",
			input: &fakeUserRepo{
				err: fmt.Errorf("get user: %w", domain.ErrNotFound),
			},
			tgID: 52,
			want: "Привет! Как тебя зовут?",
		},
		{
			name: "ошибка базы данных",
			input: &fakeUserRepo{
				err: errors.New("db down"),
			},
			tgID: 53,
			want: "Что-то пошло не так, попробуй позже",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			registration := service.NewRegistrationService(tt.input)

			got := registration.Start(ctx, tt.tgID)

			if tt.input.gotTgID != tt.tgID {
				t.Errorf("GetUserByTgID() получил ID %d, ожидали %d",
					tt.input.gotTgID, tt.tgID)
			}

			if got.Text != tt.want {
				t.Errorf("Start().Text = %q, ожидали %q", got.Text, tt.want)
			}
		})
	}
}
