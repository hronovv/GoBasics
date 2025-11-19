package scanner

import (
	"fmt"
	"project/todo"

	"github.com/k0kubun/pp"
)

func printPrompt() {
	fmt.Println("Введите команду: ")
}

func printExit() {
	fmt.Println("Получен запрос на выход, программа завершает работу")
}

func completedTask(title string) {
	fmt.Println("Задача '" + title + "' была успешно добавлена\n")
}

func printTasks(tasks map[string]todo.Task) {
	pp.Println(tasks)
}

func deletedTask(title string) {
	fmt.Println("Задача '" + title + "' была успешно удалена\n")
}

func doneTask(title string) {
	fmt.Println("Задача '" + title + "' была успешно выполнена\n")
}

func printHelp() {
	fmt.Println("Список команд:")
	fmt.Println("1. help")
	fmt.Println("-- эта команда позволяет узнать доступные команды и их формат")
	fmt.Println("")
	fmt.Println("2. add {заголовок задачи из одного слова} {текст задачи из одного или нескольких слов}")
	fmt.Println("-- эта команда позволяет добавлять новые задачи в список задач")
	fmt.Println("")
	fmt.Println("3. list")
	fmt.Println("-- эта команда позволяет получить полный список всех задач")
	fmt.Println("")
	fmt.Println("4. del {заголовок существующей задачи}")
	fmt.Println("-- эта команда позволяет удалить задачу по её заголовку")
	fmt.Println("")
	fmt.Println("5. done {заголовок существующей задачи}")
	fmt.Println("-- эта команда позволяет отменить задачу как выполненную")
	fmt.Println("")
	fmt.Println("6. events")
	fmt.Println("-- эта команда позволяет получить список всех событий")
	fmt.Println("")
	fmt.Println("7. exit")
	fmt.Println("-- эта команда позволяет завершить выполнение программы")
	fmt.Println("")
}

func printEvents(events []event) {
	pp.Println(events)
}
