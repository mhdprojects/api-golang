package repository

import (
	"gorm.io/gorm"
	"mhdprojects.com/go-backend-projects/internal/model"
)

type UserRepository interface {
	Create(u *model.User) error
	FindByEmail(email string) (*model.User, error)
	FindByID(id uint) (*model.User, error)
}

type userRepo struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository { return &userRepo{db} }

func (r *userRepo) Create(u *model.User) error { return r.db.Create(u).Error }

func (r *userRepo) FindByEmail(email string) (*model.User, error) {
	var out model.User
	if err := r.db.Where("email = ?", email).First(&out).Error; err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *userRepo) FindByID(id uint) (*model.User, error) {
	var out model.User
	if err := r.db.First(&out, id).Error; err != nil {
		return nil, err
	}
	return &out, nil
}
