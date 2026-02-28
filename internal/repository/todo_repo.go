package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/dibyaps/todo-server/internal/database"
	"github.com/dibyaps/todo-server/internal/domain"
)

// TodoRepo implements domain.TodoRepository
type TodoRepo struct {
	db *database.DB
}

// NewTodoRepo creates a new TodoRepo
func NewTodoRepo(db *database.DB) domain.TodoRepository {
	return &TodoRepo{db: db}
}

func (r *TodoRepo) Create(todo *domain.Todo) (*domain.Todo, error) {
	now := time.Now()
	todo.CreatedAt = now
	todo.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO todos (user_id, title, done, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`,
		todo.UserID,
		todo.Title,
		todo.Done,
		todo.CreatedAt,
		todo.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create todo: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get todo id: %w", err)
	}

	todo.ID = id
	return todo, nil
}

func (r *TodoRepo) FindByID(id int64) (*domain.Todo, error) {
	todo := &domain.Todo{}

	err := r.db.QueryRow(`
		SELECT id, user_id, title, done, created_at, updated_at, deleted_at
		FROM todos
		WHERE id = ?`,
		id,
	).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Done,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find todo by id: %w", err)
	}

	return todo, nil
}

func (r *TodoRepo) FindAll() ([]*domain.Todo, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, title, done, created_at, updated_at, deleted_at
		FROM todos
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("find all todos: %w", err)
	}
	defer rows.Close()

	return scanTodos(rows)
}

func (r *TodoRepo) FindByUserID(userID int64) ([]*domain.Todo, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, title, done, created_at, updated_at, deleted_at
		FROM todos
		WHERE user_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("find todos by user: %w", err)
	}
	defer rows.Close()

	return scanTodos(rows)
}

func (r *TodoRepo) FindDeleted() ([]*domain.Todo, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, title, done, created_at, updated_at, deleted_at
		FROM todos
		WHERE deleted_at IS NOT NULL
		ORDER BY deleted_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("find deleted todos: %w", err)
	}
	defer rows.Close()

	return scanTodos(rows)
}

func (r *TodoRepo) MarkDone(id int64, done bool) (*domain.Todo, error) {
	_, err := r.db.Exec(`
		UPDATE todos
		SET done = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		done,
		time.Now(),
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("mark todo done: %w", err)
	}

	return r.FindByID(id)
}

func (r *TodoRepo) SoftDelete(id int64) error {
	_, err := r.db.Exec(`
		UPDATE todos
		SET deleted_at = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		time.Now(),
		time.Now(),
		id,
	)
	if err != nil {
		return fmt.Errorf("soft delete todo: %w", err)
	}

	return nil
}

func (r *TodoRepo) Restore(id int64) (*domain.Todo, error) {
	_, err := r.db.Exec(`
		UPDATE todos
		SET deleted_at = NULL, updated_at = ?
		WHERE id = ?`,
		time.Now(),
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("restore todo: %w", err)
	}

	return r.FindByID(id)
}

// scanTodos is a helper to avoid repeating scan logic
func scanTodos(rows *sql.Rows) ([]*domain.Todo, error) {
	var todos []*domain.Todo

	for rows.Next() {
		todo := &domain.Todo{}
		err := rows.Scan(
			&todo.ID,
			&todo.UserID,
			&todo.Title,
			&todo.Done,
			&todo.CreatedAt,
			&todo.UpdatedAt,
			&todo.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan todo: %w", err)
		}
		todos = append(todos, todo)
	}

	return todos, nil
}
