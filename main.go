package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	input := os.Args
	if len(input) < 2 {
		log.Fatal("Invalid usage")
	}
	command := input[1]
	args := input[2:]

	var err error

	switch command {
	case "add":
		if len(args) < 1 {
			log.Fatal("Invalid usage")
		}
		err = addTask(args)
		if err != nil {
			log.Fatal("coulnd't add task")
		}
	case "delete":
		if len(args) != 1 {
			if len(args) > 1 {
				log.Fatal("Too many arguments")
			}
			log.Fatal("Invalid argument")
		}
		idx, err := parseId(args[0])
		if err != nil {
			log.Fatal("Invalid argument: %w", err)
		}
		err = deleteTask(idx)
		if err != nil {
			log.Fatal("Cound not delete task: %w", err)
		}
	case "mark-done":
		if len(args) != 1 {
			if len(args) > 1 {
				log.Fatal("Too many arguments")
			}
			log.Fatal("Invalid argument")
		}
		idx, err := parseId(args[0])
		if err != nil {
			log.Fatal("Invalid id")
		}
		err = markDone(idx)
		if err != nil {
			log.Fatal("Cound't mark as done: %w", err)
		}
	case "mark-in-progress":
		if len(args) != 1 {
			if len(args) > 1 {
				log.Fatal("Too many arguments")
			}
			log.Fatal("Invalid argument")
		}
		idx, err := parseId(args[0])
		if err != nil {
			log.Fatal("Invalid id")
		}
		err = markInProgress(idx)
		if err != nil {
			log.Fatal("Cound't mark as in-progress: %w", err)
		}
	case "update":
		if len(args) < 1 {
			log.Fatal("Invalid argument")
		}
		idx, err := parseId(args[0])
		if err != nil {
			log.Fatal("Invalid id")
		}
		updateTask(idx, args[1])
	case "list":
		if len(args) == 0 {
			listTasks("")
		} else {
			st := Status(args[0])
			switch st {
			case todo:
				listTasks(todo)
			case inprogress:
				listTasks(inprogress)
			case done:
				listTasks(done)
			default:
				log.Fatalf("unknown status: %s", st)
			}
		}
	default:
		log.Fatal("Invalid command, use \"Add or Update or List or Delete\"")

	}
}

func parseId(id string) (int, error) {
	idx, err := strconv.Atoi(id)
	if err != nil {
		return 0, fmt.Errorf("failed to parse id: %w", err)
	}
	return idx, nil
}
