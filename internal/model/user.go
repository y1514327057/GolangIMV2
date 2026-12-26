package model

import (
	"errors"
	"time"
)

var ErrAccountExists = errors.New("账号已存在")

type User struct {
	ID           uint64    `json:"id"`
	Account      string    `json:"account"`
	PasswordHash string    `json:"-"`
	Nickname     string    `json:"nickname"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
