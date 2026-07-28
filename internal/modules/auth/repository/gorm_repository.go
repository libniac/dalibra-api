package repository

import (
	"context"
	"errors"
	"fmt"

	"dalibra-api/internal/modules/auth/domain"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type GORMRepository struct {
	db *gorm.DB
}

func NewGORMRepository(db *gorm.DB) *GORMRepository {
	return &GORMRepository{db: db}
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&userModel{})
}

func (r *GORMRepository) Create(ctx context.Context, user *domain.User) error {
	model := modelFromDomain(user)
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return translateError(err)
	}
	created := domainFromModel(model)
	*user = created
	return nil
}

func (r *GORMRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.User, error) {
	var model userModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return nil, translateError(err)
	}
	user := domainFromModel(model)
	return &user, nil
}

func (r *GORMRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	var model userModel
	if err := r.db.WithContext(ctx).First(&model, "email = ?", email).Error; err != nil {
		return nil, translateError(err)
	}
	user := domainFromModel(model)
	return &user, nil
}

func translateError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrUserNotFound
	}
	var mysqlErr *driver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return domain.ErrEmailAlreadyExists
	}
	return fmt.Errorf("user repository: %w", err)
}
