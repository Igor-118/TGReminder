package domain

import (
	"time"
)

type Reminder struct {
	ID       int64     // dateid
	UserID   int64     // user_id
	Text     string    // description
	RemindAt time.Time // time_announce
}

type DueReminder struct {
	ID   int64 // reminders.dateid
	TgID int64 // users.tg_id — куда отправлять
	Text string
}
