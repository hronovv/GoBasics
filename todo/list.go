package todo

type TodoList struct {
	tasks map[string]Task
}

func NewList() *TodoList {
	return &TodoList{
		make(map[string]Task),
	}
}
func (list *TodoList) AddTask(task Task) {
	list.tasks[task.Title] = task
}

func (list TodoList) GetTasks() map[string]Task {
	return list.tasks
}

func (list *TodoList) CompeleteTask(title string) string {
	task, ok := list.tasks[title]
	if ok {
		task.Done()
		list.tasks[title] = task
		return ""
	} else {
		return TaskNotFound
	}
}

func (list *TodoList) DeleteTask(title string) string {
	_, ok := list.tasks[title]
	if !ok {
		return TaskNotFound
	} else {
		delete(list.tasks, title)
		return ""
	}
}
