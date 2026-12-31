package main

import (
	"errors"
	"log"
	"os"

	"github.com/kakengloh/tsk/cmd"
	"github.com/kakengloh/tsk/driver"
	"github.com/kakengloh/tsk/repository"
)

func main() {
	if err := run(); err != nil {
		var conflict *repository.RevisionConflict
		var threadConflict *repository.ThreadConflict
		var taskConflict *repository.TaskConflict
		if errors.As(err, &taskConflict) || errors.As(err, &conflict) || errors.As(err, &threadConflict) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

func run() error {
	// Database
	db, err := driver.NewBolt()
	if err != nil {
		log.Fatalf("failed to connect to BoltDB: %s", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	// Config repository
	cr, err := repository.NewBoltConfigRepository(db)
	if err != nil {
		log.Fatalf("failed to initialize config repository: %s", err)
	}

	// Task repository
	tr, err := repository.NewBoltTaskRepository(db)
	if err != nil {
		log.Fatalf("failed to initialize task repository: %s", err)
	}

	cmd.Init(cr, tr)
	return cmd.Execute()
}
