package scanner

import (
	"bufio"
	"os"
	"project/todo"
	"strings"
)

type Scanner struct {
	todoList *todo.TodoList
	events   []event
}

func NewScanner(todoList *todo.TodoList) *Scanner {
	return &Scanner{
		todoList: todoList,
	}
}

func (s *Scanner) Start() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		printPrompt()
		ok := scanner.Scan()
		if !ok {
			return
		}
		inputString := scanner.Text()
		result := s.process(inputString)
		if result != "" {
			if result == exitRequest {
				printExit()
				return
			}
		}
		myEvent := newEvent(result, inputString)
		s.events = append(s.events, myEvent)
	}
}

func (s *Scanner) process(input string) string {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return empyInput
	}

	command := fields[0]

	if command == "exit" {
		return exitRequest
	}

	if command == "add" {
		return s.commandAdd(fields)
	}

	if command == "list" {
		return s.commandList(fields)
	}

	if command == "del" {
		return s.commandDelete(fields)
	}

	if command == "done" {
		return s.commandDone(fields)
	}

	if command == "help" {
		return s.commandHelp(fields)
	}

	if command == "events" {
		return s.commandEvents(fields)
	}

	return unknownCommand

}
func (s *Scanner) commandAdd(fields []string) string {
	if len(fields) < 3 {
		return incorrectArgs
	}
	title := fields[1]
	description := strings.Join(fields[2:], " ")

	newTask := todo.NewTask(title, description)
	s.todoList.AddTask(newTask)
	completedTask(title)

	return ""
}

func (s *Scanner) commandList(fields []string) string {
	if len(fields) > 1 {
		return incorrectArgs
	}

	printTasks(s.todoList.GetTasks())
	return ""
}

func (s *Scanner) commandDelete(fields []string) string {
	if len(fields) > 2 {
		return incorrectArgs
	}
	title := fields[1]
	result := s.todoList.DeleteTask(title)
	if result == "" {
		deletedTask(title)
		return ""
	}
	return result
}

func (s *Scanner) commandDone(fields []string) string {
	if len(fields) > 2 {
		return incorrectArgs
	}
	title := fields[1]
	result := s.todoList.CompeleteTask(title)
	if result == "" {
		doneTask(title)
		return ""
	}
	return result
}

func (s *Scanner) commandHelp(fields []string) string {
	if len(fields) > 1 {
		return incorrectArgs
	}

	printHelp()
	return ""
}

func (s *Scanner) commandEvents(fields []string) string {
	if len(fields) > 1 {
		return incorrectArgs
	}
	printEvents(s.events)
	return ""
}
