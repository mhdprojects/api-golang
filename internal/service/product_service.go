package service

import (
	"errors"

	"mhdprojects.com/go-backend-projects/internal/model"
	"mhdprojects.com/go-backend-projects/internal/repository"
)

type ProductFilter struct {
	CategoryID *uint
	Page       int
	Limit      int
}

type ProductService interface {
	Create(p *model.Product) error
	GetAll() ([]model.Product, error)
	GetFiltered(f ProductFilter) ([]model.Product, int64, error)
	GetByID(id uint) (*model.Product, error)
	Update(id uint, input *model.Product) (*model.Product, error)
	Delete(id uint) error
}

type productService struct {
	repo         repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

func NewProductService(r repository.ProductRepository, cr repository.CategoryRepository) ProductService {
	return &productService{repo: r, categoryRepo: cr}
}

func (s *productService) Create(p *model.Product) error {
	if p.Name == "" || p.SKU == "" {
		return errors.New("name and SKU required")
	}

	if _, err := s.categoryRepo.FindById(p.CategoryID); err != nil {
		return errors.New("invalid category_id")
	}

	return s.repo.Create(p)
}

func (s *productService) GetAll() ([]model.Product, error) {
	return s.repo.FindAll()
}

func (s *productService) GetFiltered(f ProductFilter) ([]model.Product, int64, error) {

	return s.repo.FindFiltered(f.CategoryID, f.Page, f.Limit)
}

func (s *productService) GetByID(id uint) (*model.Product, error) {
	return s.repo.FindByID(id)
}

func (s *productService) Update(id uint, input *model.Product) (*model.Product, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.SKU = input.SKU
	existing.Price = input.Price
	existing.Stock = input.Stock

	return existing, s.repo.Update(existing)
}

func (s *productService) Delete(id uint) error {
	return s.repo.Delete(id)
}
