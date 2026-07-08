package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidPassword = errors.New("invalid password")
)

type User struct {
	id        string
	firstname string
	lastname  string
	email     string
	password  string
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(id, email, firstname, lastname, password string) (*User, error) {
	if password == "" {
		return &User{}, ErrInvalidPassword
	}

	if email == "" {
		return &User{}, ErrInvalidEmail
	}

	now := time.Now()
	return &User{
		id:        id,
		email:     email,
		firstname: firstname,
		lastname:  lastname,
		password:  password,
		createdAt: now,
	}, nil
}

func (u *User) ID() string           { return u.id }
func (u *User) Email() string        { return u.email }
func (u *User) Password() string     { return u.password }
func (u *User) Firstname() string    { return u.firstname }
func (u *User) Lastname() string     { return u.lastname }
func (u *User) CreatedAt() time.Time { return u.createdAt }
