package repository

import (
	"gorm.io/gorm"
	"mhdprojects.com/go-backend-projects/internal/model"
)

type CategoryRepository interface {
	Create(m *model.Category) error
	FindAll() ([]model.Category, error)
	FindById(id uint) (*model.Category, error)
	Update(m *model.Category) error
	Delete(id uint) error
}

type categoryRepo struct {
	db *gorm.DB
}

// Create implements CategoryRepository.
func (c *categoryRepo) Create(m *model.Category) error {
	return c.db.Create(m).Error
}

// Delete implements CategoryRepository.
func (c *categoryRepo) Delete(id uint) error {
	return c.db.Delete(&model.Category{}, id).Error
}

// FindAll implements CategoryRepository.
func (c *categoryRepo) FindAll() ([]model.Category, error) {
	var categories []model.Category
	err := c.db.Find(&categories).Error

	return categories, err
}

// FindById implements CategoryRepository.
func (c *categoryRepo) FindById(id uint) (*model.Category, error) {
	var category model.Category
	err := c.db.First(&category, id).Error

	if err != nil {

		return nil, err
	}

	return &category, nil
}

// Update implements CategoryRepository.
func (c *categoryRepo) Update(m *model.Category) error {
	return c.db.Save(m).Error
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepo{db}
}
