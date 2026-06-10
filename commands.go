package main

import (
	"fmt"
	"time"
)

func addTask(newTasks []string) error {
	tasks, err := loadTask()
	if err != nil {
		return fmt.Errorf("error occurred while adding task: %w", err)
	}

	for _, t := range newTasks {
		id := newId(tasks) // no error return needed anymore
		now := time.Now()
		task := Task{
			ID:          id,
			Description: t,
			Status:      todo,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		tasks = append(tasks, task)
		fmt.Println("Added Task:", task.ID)
	}

	if err := saveTasks(tasks); err != nil {
		return fmt.Errorf("failed saving new tasks: %w", err)
	}
	return nil
}

func deleteTask(taskId int) error {
	tasks, err := loadTask()
	if err != nil {
		return fmt.Errorf("failed to load tasks: %w", err)
	}

	for idx, t := range tasks {
		if t.ID == taskId {
			tasks = append(tasks[:idx], tasks[idx+1:]...)
			if err := saveTasks(tasks); err != nil {
				return fmt.Errorf("failed to save after delete: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("id does not exist")
}

func markDone(idx int) error {
	tasks, err := loadTask()
	if err != nil {
		return fmt.Errorf("couldn't load tasks: %w", err)
	}

	for i, t := range tasks {
		if t.ID == idx {
			tasks[i].Status = done
			tasks[i].UpdatedAt = time.Now()
			if err := saveTasks(tasks); err != nil {
				return fmt.Errorf("failed to save after marking done: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("id not found")
}

func markInProgress(idx int) error {
	tasks, err := loadTask()
	if err != nil {
		return fmt.Errorf("couldn't load tasks: %w", err)
	}

	for i, t := range tasks {
		if t.ID == idx {
			tasks[i].Status = inprogress
			tasks[i].UpdatedAt = time.Now()
			if err := saveTasks(tasks); err != nil {
				return fmt.Errorf("failed to save after marking in-progress: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("id not found")
}

func updateTask(idx int, desc string) error {
	tasks, err := loadTask()
	if err != nil {
		return fmt.Errorf("couldn't load tasks: %w", err)
	}

	for i, t := range tasks {
		if t.ID == idx {
			tasks[i].Description = desc
			tasks[i].UpdatedAt = time.Now()
			if err := saveTasks(tasks); err != nil {
				return fmt.Errorf("failed to save after update: %w", err)
			}
			return nil
		}
	}

	return fmt.Errorf("id not found")
}

func listTasks(status Status) error {
	tasks, err := loadTask()
	if err != nil {
		return fmt.Errorf("error loading tasks: %w", err)
	}

	var filtered []Task
	for _, t := range tasks {
		if t.Status == status || status == "" {
			filtered = append(filtered, t)
		}
	}

	if len(filtered) == 0 {
		if status == "" {
			fmt.Println("no tasks to list")
		} else {
			fmt.Printf("no tasks with status \"%s\"\n", status)
		}
		return nil
	}

	fmt.Printf("\n%-5s  %-12s  %s\n", "ID", "STATUS", "DESCRIPTION")
	fmt.Println("-----  ------------  ------------------------")

	for _, t := range filtered {
		fmt.Printf("%-5d  %-12s  %s\n", t.ID, t.Status, t.Description)
	}
	fmt.Println()

	return nil
}