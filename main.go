package main

import (
	"fmt"
	// "time"
	// "math"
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
	fmt.Println("Welcome to Go To Do!")
	add("To buy milk")
	add("To do homework")
	add("Go to the gym")
	listTasks()
}
