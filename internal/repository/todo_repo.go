package repository

import (
	"context"
	"time"
	"todo-app/backend/internal/model"

	"github.com/jackc/pgx/v5"
)

type TodoRepository interface {
	GetAll(userID int) ([]model.Todo, error)
	GetByID(id, userID int) (model.Todo, error)
	Create(todo model.Todo) (model.Todo, error)
	Update(id, userID int, todo model.Todo) (model.Todo, error)
	Delete(id, userID int) error
}

type pgxTodoRepository struct {
	db *pgx.Conn
}

func NewTodoRepository(db *pgx.Conn) TodoRepository {
	return &pgxTodoRepository{db: db}
}

// scanTodo diubah untuk menyertakan kolom baru
func (r *pgxTodoRepository) scanTodo(row pgx.Row) (model.Todo, error) {
	var t model.Todo
	err := row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// Sekarang semua query akan menyertakan `user_id` untuk keamanan data
func (r *pgxTodoRepository) GetAll(userID int) ([]model.Todo, error) {
	query := `SELECT id, user_id, title, description, completed, created_at, updated_at 
			  FROM todos WHERE deleted_at IS NULL AND user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []model.Todo
	for rows.Next() {
		t, err := r.scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *pgxTodoRepository) GetByID(id, userID int) (model.Todo, error) {
	query := `SELECT id, user_id, title, description, completed, created_at, updated_at 
			  FROM todos WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`
	row := r.db.QueryRow(context.Background(), query, id, userID)
	return r.scanTodo(row)
}

func (r *pgxTodoRepository) Create(todo model.Todo) (model.Todo, error) {
	query := `INSERT INTO todos (user_id, title, description, completed) VALUES ($1, $2, $3, $4) 
			  RETURNING id, user_id, title, description, completed, created_at, updated_at`
	row := r.db.QueryRow(context.Background(), query, todo.UserID, todo.Title, todo.Description, todo.Completed)
	return r.scanTodo(row)
}

func (r *pgxTodoRepository) Update(id, userID int, todo model.Todo) (model.Todo, error) {
	query := `UPDATE todos SET title = $1, description = $2, completed = $3, updated_at = NOW() 
			  WHERE id = $4 AND user_id = $5 AND deleted_at IS NULL 
			  RETURNING id, user_id, title, description, completed, created_at, updated_at`
	row := r.db.QueryRow(context.Background(), query, todo.Title, todo.Description, todo.Completed, id, userID)
	return r.scanTodo(row)
}

func (r *pgxTodoRepository) Delete(id, userID int) error {
	query := "UPDATE todos SET deleted_at = $1 WHERE id = $2 AND user_id = $3"
	_, err := r.db.Exec(context.Background(), query, time.Now(), id, userID)
	return err
}
