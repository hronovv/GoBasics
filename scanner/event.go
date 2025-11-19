package scanner

import "time"

type event struct {
	Description  string
	UserInput    string
	CreationTime time.Time
}

func newEvent(description string, user_input string) event {
	return event{
		Description:  description,
		UserInput:    user_input,
		CreationTime: time.Now(),
	}
}
