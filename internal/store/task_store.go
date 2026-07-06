package store

import (
	"fmt"
	"go-test/internal/model"
	"sync"
	"time"
)

type TaskStore struct {
	mu    sync.RWMutex
	tasks map[int]*model.Task
	nextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore {
		tasks: make(map[int]*model.Task),
		nextID: 1,
	}
}

type Repository interface {
	GetAll(status string) ([]*model.Task, error)
	GetByID(id int) (*model.Task, error)
	Create(req *model.CreateTaskRequest) (*model.Task, error)
	Update(id int, req *model.UpdateTaskRequest) (*model.Task, error)
	Delete(id int) error
}

func (s *TaskStore) GetAll(statusFilter string) ([]*model.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*model.Task

	for _, task := range s.tasks {
		if statusFilter == "" || string(task.Status) == statusFilter {
			result = append(result, task)
		}
	}

	return result, nil
}

func (s *TaskStore) GetByID(id int) (*model.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, error := s.tasks[id]

	if !error {
		return nil, fmt.Errorf("task with id %d not found", id)
	}

	return task, nil
}

func (s *TaskStore) Create (req *model.CreateTaskRequest) (*model.Task, error) {
	if req.Title == "" {
		return nil, fmt.Errorf("title is required")
	}

	if req.Status != "" && !req.Status.IsValid() {
		return nil, fmt.Errorf("invalid status: %s (must be TODO, IN_PROGRESS, or DONE)", req.Status)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Status == "" {
		req.Status = model.StatusTodo
	}

	now := time.Now()

	task := &model.Task {
		ID: s.nextID,
		Title: req.Title,
		Description: req.Description,
		Status: req.Status,
		Priority: req.Priority,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.tasks[s.nextID] = task
	s.nextID++

	return task, nil
}

func (s *TaskStore) Update(id int, req *model.UpdateTaskRequest) (*model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, error := s.tasks[id]

	if !error {
		return nil, fmt.Errorf("task with id: %d not found", id)
	}

	if req.Title != nil {
		if *req.Title == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		task.Title = *req.Title
	}

	if req.Description != nil {
		task.Description = *req.Description
	}

	if req.Status != nil {
		if !req.Status.IsValid() {
			return nil, fmt.Errorf("invalid status: %s", *req.Status)
		}
		task.Status = *req.Status
	}

	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	task.UpdatedAt = time.Now()
	return task, nil
}

func (s *TaskStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.tasks[id]

	if !exists {
		return fmt.Errorf("task with %d not found", id)
	}

	delete(s.tasks, id)

	return nil
}