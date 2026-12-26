package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golangim/internal/model"
	"golangim/internal/password"
)

var ErrInvalidInput = errors.New("输入不合法")

var accountPattern = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)

// 接口
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByAccount(ctx context.Context, account string) (*model.User, error)
	FindByID(ctx context.Context, id uint64) (*model.User, error)
}

type UserService struct {
	users UserRepository
}

// 构造注入
func NewUserService(users UserRepository) *UserService {
	return &UserService{users: users}
}

type RegisterInput struct {
	Account  string
	Password string
	Nickname string
}

func (s *UserService) Register(
	ctx context.Context,
	input RegisterInput,
) (*model.User, error) {
	account := strings.ToLower(strings.TrimSpace(input.Account))
	nickname := strings.TrimSpace(input.Nickname)

	if !accountPattern.MatchString(account) {
		return nil, fmt.Errorf(
			"%w: 账号需为3～32位字母、数字或下划线",
			ErrInvalidInput,
		)
	}

	length := utf8.RuneCountInString(input.Password)
	if length < 15 || length > 128 {
		return nil, fmt.Errorf(
			"%w: 密码需为15～128个字符",
			ErrInvalidInput,
		)
	}

	if nickname == "" || utf8.RuneCountInString(nickname) > 64 {
		return nil, fmt.Errorf(
			"%w: 昵称需为1～64个字符",
			ErrInvalidInput,
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	hash, err := password.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("生成密码哈希: %w", err)
	}

	user := &model.User{
		Account:      account,
		PasswordHash: hash,
		Nickname:     nickname,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
