package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/dibyaps/todo-server/internal/database"
	"github.com/dibyaps/todo-server/internal/domain"
)

// UserRepo implements domain.UserRepository
type UserRepo struct {
	db *database.DB
}

// NewUserRepo creates a new UserRepo
func NewUserRepo(db *database.DB) domain.UserRepository {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(user *domain.User) (*domain.User, error) {
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO users (email, name, password, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		user.Email,
		user.Name,
		user.Password,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get user id: %w", err)
	}

	user.ID = id
	return user, nil
}

func (r *UserRepo) FindByID(id int64) (*domain.User, error) {
	user := &domain.User{}

	err := r.db.QueryRow(`
		SELECT id, email, name, password, role, created_at, updated_at, deleted_at
		FROM users
		WHERE id = ? AND deleted_at IS NULL`,
		id,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.Password,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // not found
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}

	return user, nil
}

func (r *UserRepo) FindByEmail(email string) (*domain.User, error) {
	user := &domain.User{}

	err := r.db.QueryRow(`
		SELECT id, email, name, password, role, created_at, updated_at, deleted_at
		FROM users
		WHERE email = ? AND deleted_at IS NULL`,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.Password,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // not found
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepo) FindByName(name string) (*domain.User, error) {
	user := &domain.User{}

	err := r.db.QueryRow(`
		SELECT id, email, name, password, role, created_at, updated_at, deleted_at
		FROM users
		WHERE name = ? AND deleted_at IS NULL`,
		name,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.Password,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find user by name: %w", err)
	}

	return user, nil
}

func (r *UserRepo) FindAll() ([]*domain.User, error) {
	rows, err := r.db.Query(`
		SELECT id, email, name, password, role, created_at, updated_at, deleted_at
		FROM users
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("find all users: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		user := &domain.User{}
		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Name,
			&user.Password,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *UserRepo) Update(user *domain.User) (*domain.User, error) {
	user.UpdatedAt = time.Now()

	_, err := r.db.Exec(`
		UPDATE users
		SET email = ?, name = ?, password = ?, role = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		user.Email,
		user.Name,
		user.Password,
		user.Role,
		user.UpdatedAt,
		user.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}

	return user, nil
}

func (r *UserRepo) SoftDelete(id int64) error {
	_, err := r.db.Exec(`
		UPDATE users
		SET deleted_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		time.Now(),
		id,
	)
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}

	return nil
}
