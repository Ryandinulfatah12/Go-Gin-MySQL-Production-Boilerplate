package user

import (
	"context"
	"fmt"

	"boilerplate-gin-mysql/pkg/pagination"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id uint64) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	List(ctx context.Context, params pagination.Params) ([]User, int64, error)
	Update(ctx context.Context, user *User, fields map[string]any) error
	Delete(ctx context.Context, id uint64) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) Create(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *GormRepository) FindByID(ctx context.Context, id uint64) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).First(&user, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormRepository) List(ctx context.Context, params pagination.Params) ([]User, int64, error) {
	query := r.db.WithContext(ctx).Model(&User{})
	if params.Search != "" {
		like := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR email LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []User
	if err := query.
		Select("id", "uuid", "name", "email", "status", "created_at", "updated_at").
		Order(fmt.Sprintf("%s %s", params.Sort, params.Order)).
		Limit(params.Limit).
		Offset(params.Offset).
		Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *GormRepository) Update(ctx context.Context, user *User, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(user).Updates(fields).Error
}

func (r *GormRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&User{}, "id = ?", id).Error
}
