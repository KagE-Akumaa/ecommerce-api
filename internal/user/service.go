package user

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

var ErrInvalidUser = errors.New("invalid user")

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Register(req RegisterRequest) (User, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if name == "" {
		return User{}, fmt.Errorf("%w: name is required", ErrInvalidUser)
	}

	address, err := mail.ParseAddress(email)

	if err != nil || address.Address != email {
		return User{}, fmt.Errorf("%w: invalid email address", ErrInvalidUser)
	}

	if utf8.RuneCountInString(req.Password) < 15 {
		return User{}, fmt.Errorf("%w: password must contain at least 15 characters", ErrInvalidUser)
	}

	if len(req.Password) > 1024 {
		return User{}, fmt.Errorf("%w: password is too long", ErrInvalidUser)
	}

	hash, err := hashPassword(req.Password)

	if err != nil {
		return User{}, err
	}

	user := User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         "customer",
	}

	return s.repo.Create(user)

}
