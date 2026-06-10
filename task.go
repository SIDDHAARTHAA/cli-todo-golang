package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Status string

const file = "tasks.json"

const (
	todo       Status = "todo"
	done       Status = "done"
	inprogress Status = "inprogress"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func loadTask() ([]Task, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return []Task{}, fmt.Errorf("Failed reding tasks: %w", err)
	}

	if len(data) == 0 {
		return []Task{}, nil
	}

	var tasks []Task

	if err := json.Unmarshal(data, &tasks); err != nil {
		return []Task{}, fmt.Errorf("Failed parsig json: %w", err)
	}

	return tasks, nil
}

func newId(tasks []Task) (int, error) {
	maxId := 0
	for _, t := range tasks {
		if t.ID > maxId {
			maxId = t.ID
		}
	}
	return maxId + 1, nil
}


func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode tasks %w",err)
	}

	if err := os.WriteFile(file, data, 0644); err != nil {
		return fmt.Errorf("failed writing to file %w", err)
	}

	return nil
}