package main

import (
	"context"
	"fmt"
	"log"

	"go-project-architecture-lab/internal/memory"
	"go-project-architecture-lab/internal/taskservice"
)

func main() {
	// Construct the infrastructure dependency.
	repository := memory.NewTaskRepository()

	// Inject the repository into the application service.
	service, err := taskservice.NewService(repository)
	if err != nil {
		log.Fatalf("create task service: %v", err)
	}

	ctx := context.Background()

	// Exercise the application.
	created, err := service.CreateTask(ctx, "task-1", "Learn Go project architecture")
	if err != nil {
		log.Fatalf("create task: %v", err)
	}

	fmt.Printf("Created task: %+v\n", created)

	completed, err := service.CompleteTask(ctx, created.ID)
	if err != nil {
		log.Fatalf("complete task: %v", err)
	}

	fmt.Printf("Completed task: %+v\n", completed)

	tasks, err := service.ListTasks(ctx)
	if err != nil {
		log.Fatalf("list tasks: %v", err)
	}

	fmt.Printf("Total tasks: %d\n", len(tasks))
}
