package main

import (
	scanner2 "project/scanner"
	"project/todo"
)

func main() {
	todoList := todo.NewList()
	scanner := scanner2.NewScanner(todoList)
	scanner.Start()
}
