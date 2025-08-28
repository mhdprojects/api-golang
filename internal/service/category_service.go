package service

import (
	"errors"

	"mhdprojects.com/go-backend-projects/internal/model"
	"mhdprojects.com/go-backend-projects/internal/repository"
)

type CategoryService interface {
	Create(m *model.Category) error
	GetAll() ([]model.Category, error)
	GetById(id uint) (*model.Category, error)
	Update(id uint, m *model.Category) (*model.Category, error)
	Delete(id uint) error
}

type categoryService struct {
	repo repository.CategoryRepository
}

func (c *categoryService) Create(m *model.Category) error {
	if m.Name == "" {
		return errors.New("name required")
	}

	return c.repo.Create(m)
}

func (c *categoryService) Delete(id uint) error {
	return c.repo.Delete(id)
}

func (c *categoryService) GetAll() ([]model.Category, error) {
	return c.repo.FindAll()
}

func (c *categoryService) GetById(id uint) (*model.Category, error) {
	return c.repo.FindById(id)
}

func (c *categoryService) Update(id uint, m *model.Category) (*model.Category, error) {
	existing, err := c.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	existing.Name = m.Name

	return existing, c.repo.Update(existing)
}

func NewCategoryRepository(r repository.CategoryRepository) CategoryService {
	return &categoryService{repo: r}
}
