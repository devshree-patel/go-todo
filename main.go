package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func loadTasks() []Task {

	data, err := os.ReadFile("tasks.json")

	if err != nil {
		return []Task{}
	}

	var tasks []Task

	json.Unmarshal(data, &tasks)

	return tasks
}

func saveTasks(tasks []Task) {

	data, _ := json.MarshalIndent(tasks, "", "  ")

	os.WriteFile("tasks.json", data, 0644)
}

func addTask(title string) {

	tasks := loadTasks()

	task := Task{
		ID:        len(tasks) + 1,
		Title:     title,
		Completed: false,
	}

	tasks = append(tasks, task)

	saveTasks(tasks)

	fmt.Println("Task Added!")
}

func main() {
	addTask("Learn Go")
}
