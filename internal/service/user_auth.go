package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golangim/internal/model"
	"golangim/internal/password"
)

var (
	ErrInvalidCredentials = errors.New("账号或密码错误")
	ErrUnauthenticated    = errors.New("登录已失效")
)

type LoginInput struct {
	Account  string
	Password string
}

func (s *UserService) Login(
	ctx context.Context,
	input LoginInput,
) (*model.User, error) {
	account := strings.ToLower(strings.TrimSpace(input.Account))

	if !accountPattern.MatchString(account) ||
		input.Password == "" ||
		utf8.RuneCountInString(input.Password) > 128 {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.FindByAccount(ctx, account)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	match, err := password.Verify(input.Password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("校验密码: %w", err)
	}
	if !match {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

func (s *UserService) CurrentUser(
	ctx context.Context,
	id uint64,
) (*model.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUnauthenticated
	}

	return user, nil
}
