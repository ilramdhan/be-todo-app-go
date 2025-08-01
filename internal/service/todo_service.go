package service

import (
	"todo-app/backend/internal/model"
	"todo-app/backend/internal/repository"
)

type TodoService interface {
	GetAllTodos(userID int) ([]model.Todo, error)
	GetTodoByID(id, userID int) (model.Todo, error)
	CreateTodo(todo model.Todo) (model.Todo, error)
	UpdateTodo(id, userID int, todo model.Todo) (model.Todo, error)
	DeleteTodo(id, userID int) error
}

type todoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) GetAllTodos(userID int) ([]model.Todo, error) {
	return s.repo.GetAll(userID)
}

func (s *todoService) GetTodoByID(id, userID int) (model.Todo, error) {
	return s.repo.GetByID(id, userID)
}

func (s *todoService) CreateTodo(todo model.Todo) (model.Todo, error) {
	return s.repo.Create(todo)
}

func (s *todoService) UpdateTodo(id, userID int, todo model.Todo) (model.Todo, error) {
	return s.repo.Update(id, userID, todo)
}

func (s *todoService) DeleteTodo(id, userID int) error {
	return s.repo.Delete(id, userID)
}
