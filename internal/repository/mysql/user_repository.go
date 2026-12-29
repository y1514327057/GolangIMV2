package mysql

import (
	"context"
	"errors"
	"fmt"

	"golangim/internal/model"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// 创建用户
func (r *UserRepository) Create(
	ctx context.Context,
	user *model.User,
) error {
	err := r.db.WithContext(ctx).Create(user).Error
	if err == nil {
		return nil
	}

	var mysqlErr *mysqldriver.MySQLError
	// 1062重复插入
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return model.ErrAccountExists
	}

	return fmt.Errorf("创建用户: %w", err)
}

// 根据账号名找用户
func (r *UserRepository) FindByAccount(
	ctx context.Context,
	account string,
) (*model.User, error) {
	var user model.User

	err := r.db.WithContext(ctx).
		Where("account = ?", account).
		Take(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*model.User, error) {
	var user model.User

	err := r.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户: %w", err)
	}
	// 会发生逃逸，go编译器做的
	return &user, nil
}
