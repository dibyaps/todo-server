package domain

import "time"

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type User struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"`
	Role      Role       `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

type UserRepository interface {
	Create(user *User) (*User, error)
	FindByID(id int64) (*User, error)
	FindByEmail(email string) (*User, error)
	FindByName(name string) (*User, error)
	FindAll() ([]*User, error)
	Update(user *User) (*User, error)
	SoftDelete(id int64) error
}
