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

func main() {
	fmt.Println("Welcome to Go To Do!")
	fmt.Println("Write 'help' for list of commands.")
}
