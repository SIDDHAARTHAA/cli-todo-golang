package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	// log.Fatal vs log.Fatalf:
	// log.Fatal(args...)   → like fmt.Println, no format string, just prints args
	// log.Fatalf(fmt, ...) → like fmt.Printf, takes a format string + values
	//
	// Both call os.Exit(1) after printing, so the program stops immediately.
	// Both also prepend a timestamp automatically:
	//   2009/11/10 23:00:00 your message here
	//
	// For plain messages with no variables → log.Fatal
	// For messages that include a variable  → log.Fatalf

	input := os.Args
	if len(input) < 2 {
		// Output: 2009/11/10 23:00:00 Invalid usage
		log.Fatal("Invalid usage")
	}
	command := input[1]
	args := input[2:]

	// err is declared here so all switch cases can assign to it,
	// and we handle it once at the bottom instead of after every call.
	var err error

	switch command {
	case "add":
		if len(args) < 1 {
			log.Fatal("Invalid usage: task-cli add <description>")
		}
		err = addTask(args)

	case "delete":
		if len(args) != 1 {
			if len(args) > 1 {
				log.Fatal("Too many arguments")
			}
			log.Fatal("Invalid argument: task-cli delete <id>")
		}
		// Using := here creates a new scoped err just for parseId.
		idx, parseErr := parseId(args[0])
		if parseErr != nil {
			// Output: 2009/11/10 23:00:00 Invalid argument: failed to parse id: strconv.Atoi: parsing "abc": invalid syntax
			log.Fatalf("Invalid argument: %v", parseErr)
		}
		err = deleteTask(idx)

	case "mark-done":
		if len(args) != 1 {
			if len(args) > 1 {
				log.Fatal("Too many arguments")
			}
			log.Fatal("Invalid argument: task-cli mark-done <id>")
		}
		idx, parseErr := parseId(args[0])
		if parseErr != nil {
			log.Fatalf("Invalid id: %v", parseErr)
		}
		err = markDone(idx)

	case "mark-in-progress":
		if len(args) != 1 {
			if len(args) > 1 {
				log.Fatal("Too many arguments")
			}
			log.Fatal("Invalid argument: task-cli mark-in-progress <id>")
		}
		idx, parseErr := parseId(args[0])
		if parseErr != nil {
			log.Fatalf("Invalid id: %v", parseErr)
		}
		err = markInProgress(idx)

	case "update":
		if len(args) < 2 {
			log.Fatal("Invalid argument: task-cli update <id> <description>")
		}
		idx, parseErr := parseId(args[0])
		if parseErr != nil {
			log.Fatalf("Invalid id: %v", parseErr)
		}
		err = updateTask(idx, args[1])

	case "list":
		if len(args) == 0 {
			err = listTasks("")
		} else {
			st := Status(args[0])
			switch st {
			case todo, inprogress, done:
				err = listTasks(st)
			default:
				// Output: 2009/11/10 23:00:00 unknown status: blah
				log.Fatalf("unknown status \"%s\" — use: todo, in-progress, done", st)
			}
		}

	default:
		// Output: 2009/11/10 23:00:00 unknown command: fly
		log.Fatalf("unknown command: %s — use: add, update, delete, mark-done, mark-in-progress, list", command)
	}

	// Single place to handle errors from all commands.
	// If any command returns an error, it prints and exits here.
	// log.Fatalf("error: %v", err)
	// Output: 2009/11/10 23:00:00 error: id not found
	if err != nil {
		log.Fatalf("error: %v", err)
	}
}

func parseId(id string) (int, error) {
	idx, err := strconv.Atoi(id)
	if err != nil {
		return 0, fmt.Errorf("failed to parse id: %w", err)
	}
	return idx, nil
}