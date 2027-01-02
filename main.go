package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Task struct {
	ID   int
	Text string
	Done bool
}

var currentTasks []Task

var IDcounter int

func add(text string) {
	IDcounter++

	newTask := Task{
		ID:   IDcounter,
		Text: text,
	}

	currentTasks = append(currentTasks, newTask)
	fmt.Printf("Task %d was added to the list\n", newTask.ID)
}

func listTasks() {
	if len(currentTasks) == 0 {
		fmt.Println("There are no tasks in the list")
	}
	for _, task := range currentTasks {
		if task.Done {
			fmt.Printf("%d | %s - done\n", task.ID, task.Text)
		} else {
			fmt.Printf("%d | %s - not done yet\n", task.ID, task.Text)
		}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to GoToDo!")
	fmt.Println("Type 'help' for list of commands")
	fmt.Print("> ")
	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		command, argument, _ := strings.Cut(text, " ")
		switch command {
		case "help":
			fmt.Println("add - create new task\nlist - check list of current tasks\nexit - quit the program")
		case "add":
			argument = strings.TrimSpace(argument)
			if argument == "" {
				fmt.Println("Task cannot be empty")
				fmt.Print("> ")
				continue

			}
			add(argument)
		case "list":
			listTasks()
		case "":
		case "exit":
			return
		default:
			fmt.Println("Unknown command")
		}
		fmt.Print("> ")
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Reading error:", err)
	}

}
