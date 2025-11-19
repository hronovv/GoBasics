package todo

import "time"

type Task struct {
	Title          string
	Description    string
	IsCompleted    bool
	CreationTime   time.Time
	CompletionTime *time.Time // nil -> isn't completed
}

func NewTask(title string, description string) Task {
	return Task{
		Title:          title,
		Description:    description,
		IsCompleted:    false,
		CreationTime:   time.Now(),
		CompletionTime: nil,
	}
}

func (task *Task) Done() {
	task.IsCompleted = true
	currentTime := time.Now()
	task.CompletionTime = &currentTime
}
