package domain

import "time"

// Todo represents a todo item

type Todo struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	UserID    int64  `json:"user_id"`
	Done      bool   `json:"done"`	
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	
}

// IsDeleted checks if todo is soft deleted
func (t *Todo) IsDeleted() bool {
	return t.DeletedAt != nil
}

// IsOwnedBy checks if this todo belongs to a user
func (t *Todo) IsOwnedBy(userID int64) bool {
	return t.UserID == userID
}

// TodoRepository defines what database operations exist for todos
type TodoRepository interface {
	Create(todo *Todo) (*Todo, error)
	FindByID(id int64) (*Todo, error)
	FindAll() ([]*Todo, error)
	FindByUserID(userID int64) ([]*Todo, error)
	FindDeleted() ([]*Todo, error)
	MarkDone(id int64, done bool) (*Todo, error)
	SoftDelete(id int64) error
	Restore(id int64) (*Todo, error)
}