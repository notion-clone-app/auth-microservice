package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidPassword = errors.New("invalid password")
	ErrInvalidUserID   = errors.New("invalid user id")
)

type userEmail struct {
	value string
}

func NewEmail(raw string) (userEmail, error) {
	value := strings.ToLower(strings.TrimSpace(raw))

	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value {
		return userEmail{}, ErrInvalidEmail
	}

	return userEmail{value: value}, nil
}

func (e userEmail) String() string {
	return e.value
}

type User struct {
	id        string
	firstname string
	lastname  string
	email     userEmail
	password  string
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(id, emailStr, firstname, lastname, passwordHash string) (*User, error) {
	if id == "" {
		return nil, ErrInvalidUserID
	}

	if passwordHash == "" {
		return nil, ErrInvalidPassword
	}

	email, err := NewEmail(emailStr)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &User{
		id:        id,
		email:     email,
		firstname: firstname,
		lastname:  lastname,
		password:  passwordHash,
		createdAt: now,
	}, nil
}

func RestoreUser(id, emailStr, firstname, lastname, passwordHash string, createdAt, updatedAt time.Time) (*User, error) {
	u, err := NewUser(id, emailStr, firstname, lastname, passwordHash)
	if err != nil {
		return nil, err
	}
	u.createdAt = createdAt
	u.updatedAt = updatedAt
	return u, nil
}

func ValidatePassword(password string) error {
	length := len([]rune(password))
	if length < 15 || length > 128 {
		return ErrInvalidPassword
	}
	return nil
}

func (u *User) ID() string           { return u.id }
func (u *User) Email() userEmail     { return u.email }
func (u *User) PasswordHash() string { return u.password }
func (u *User) Firstname() string    { return u.firstname }
func (u *User) Lastname() string     { return u.lastname }

func (u *User) CreatedAt() time.Time { return u.createdAt }
