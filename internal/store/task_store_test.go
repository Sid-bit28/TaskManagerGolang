package store_test

import (
	"testing"

	"github.com/siddarth/task-manager/internal/model"
	"github.com/siddarth/task-manager/internal/store"
)

// TestCreateTask tests the Create method of TaskStore.
//
// Go test functions MUST:
//  1. Start with "Test"
//  2. Accept *testing.T as the only parameter
//  3. Be in a _test.go file
//
// No @Test annotation. No JUnit. Just a function.
func TestCreateTask(t *testing.T) {
	// ARRANGE — set up the test
	s := store.NewTaskStore()
	req := &model.CreateTaskRequest{
		Title:    "Buy groceries",
		Status:   model.StatusTodo,
		Priority: 1,
	}

	// ACT — run the code under test
	task, err := s.Create(req)

	// ASSERT — check the result
	// t.Fatal stops the test immediately (like JUnit's fail())
	// t.Error marks failure but continues running
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if task == nil {
		t.Fatal("expected task to be non-nil")
	}
	if task.Title != req.Title {
		t.Errorf("expected title %q, got %q", req.Title, task.Title)
	}
	if task.Status != model.StatusTodo {
		t.Errorf("expected status TODO, got %q", task.Status)
	}
	if task.ID != 1 {
		t.Errorf("expected first task to have ID 1, got %d", task.ID)
	}
	if task.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

// TestCreateTask_EmptyTitle tests that Create rejects an empty title.
//
// Naming convention: TestFunctionName_Condition
// This makes it easy to see what scenario is being tested.
func TestCreateTask_EmptyTitle(t *testing.T) {
	s := store.NewTaskStore()
	req := &model.CreateTaskRequest{Title: ""}

	_, err := s.Create(req)

	if err == nil {
		t.Fatal("expected an error for empty title, got nil")
	}
}

// TestCreateTask_InvalidStatus tests that Create rejects an invalid status.
func TestCreateTask_InvalidStatus(t *testing.T) {
	s := store.NewTaskStore()
	req := &model.CreateTaskRequest{
		Title:  "Valid title",
		Status: "INVALID_STATUS",
	}

	_, err := s.Create(req)

	if err == nil {
		t.Fatal("expected an error for invalid status, got nil")
	}
}

// TestGetByID tests retrieving a task by ID after creating it.
func TestGetByID(t *testing.T) {
	s := store.NewTaskStore()

	// Create a task first
	created, err := s.Create(&model.CreateTaskRequest{
		Title:  "Test task",
		Status: model.StatusTodo,
	})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// Now retrieve it
	retrieved, err := s.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if retrieved.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, retrieved.ID)
	}
	if retrieved.Title != created.Title {
		t.Errorf("expected title %q, got %q", created.Title, retrieved.Title)
	}
}

// TestGetByID_NotFound tests that GetByID returns an error for missing tasks.
func TestGetByID_NotFound(t *testing.T) {
	s := store.NewTaskStore()

	_, err := s.GetByID(999)

	if err == nil {
		t.Fatal("expected error for non-existent task, got nil")
	}
}

// TestUpdate tests partial updates using pointer fields.
func TestUpdate(t *testing.T) {
	s := store.NewTaskStore()

	created, _ := s.Create(&model.CreateTaskRequest{
		Title:    "Original title",
		Priority: 1,
		Status:   model.StatusTodo,
	})

	// Update only the status — title and priority should remain unchanged
	newStatus := model.StatusInProgress
	updated, err := s.Update(created.ID, &model.UpdateTaskRequest{
		Status: &newStatus,
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if updated.Status != model.StatusInProgress {
		t.Errorf("expected status IN_PROGRESS, got %q", updated.Status)
	}
	if updated.Title != "Original title" {
		t.Errorf("expected title unchanged, got %q", updated.Title)
	}
	if updated.Priority != 1 {
		t.Errorf("expected priority unchanged, got %d", updated.Priority)
	}
}

// TestDelete tests task deletion.
func TestDelete(t *testing.T) {
	s := store.NewTaskStore()

	created, _ := s.Create(&model.CreateTaskRequest{
		Title:  "Task to delete",
		Status: model.StatusTodo,
	})

	// Delete it
	err := s.Delete(created.ID)
	if err != nil {
		t.Fatalf("expected no error on delete, got: %v", err)
	}

	// Verify it's gone
	_, err = s.GetByID(created.ID)
	if err == nil {
		t.Fatal("expected error after deletion, got nil")
	}
}

// TestGetAll_StatusFilter tests filtering tasks by status.
func TestGetAll_StatusFilter(t *testing.T) {
	s := store.NewTaskStore()

	// Create tasks with different statuses
	s.Create(&model.CreateTaskRequest{Title: "Task 1", Status: model.StatusTodo})
	s.Create(&model.CreateTaskRequest{Title: "Task 2", Status: model.StatusInProgress})
	s.Create(&model.CreateTaskRequest{Title: "Task 3", Status: model.StatusTodo})

	// Filter for TODO only
	todos, err := s.GetAll("TODO")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(todos) != 2 {
		t.Errorf("expected 2 TODO tasks, got %d", len(todos))
	}

	// Get all
	all, _ := s.GetAll("")
	if len(all) != 3 {
		t.Errorf("expected 3 total tasks, got %d", len(all))
	}
}

// TestConcurrentCreates tests that concurrent task creation is safe.
//
// This test verifies our sync.RWMutex prevents data races.
// Run with: go test -race ./internal/store
// The race detector will catch any concurrency bugs.
func TestConcurrentCreates(t *testing.T) {
	s := store.NewTaskStore()
	done := make(chan struct{})

	// Launch 100 goroutines, each creating a task simultaneously
	for i := range 100 {
		go func(n int) {
			s.Create(&model.CreateTaskRequest{
				Title:  "concurrent task",
				Status: model.StatusTodo,
			})
			done <- struct{}{}
		}(i)
	}

	// Wait for all goroutines to finish
	for range 100 {
		<-done
	}

	// All 100 tasks should exist (no data lost to race conditions)
	tasks, _ := s.GetAll("")
	if len(tasks) != 100 {
		t.Errorf("expected 100 tasks after concurrent creates, got %d", len(tasks))
	}
}
