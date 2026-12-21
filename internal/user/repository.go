package user

import (
	"errors"
	"sync"
)

var ErrEmailExists = errors.New("email already registered")

type Repository struct {
	mu     sync.RWMutex
	users  map[string]User
	nextId int
}

func NewRepository() *Repository {
	return &Repository{
		users:  make(map[string]User),
		nextId: 1,
	}
}

func (r *Repository) Create(user User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[user.Email]; exists {
		return User{}, ErrEmailExists
	}

	user.ID = r.nextId
	r.nextId++

	r.users[user.Email] = user

	return user, nil
}
