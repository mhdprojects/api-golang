package repository

import (
	"gorm.io/gorm"
	"mhdprojects.com/go-backend-projects/internal/model"
)

type ProductRepository interface {
	Create(p *model.Product) error
	FindAll() ([]model.Product, error)
	FindByID(id uint) (*model.Product, error)
	Update(p *model.Product) error
	Delete(id uint) error
	FindFiltered(categoryID *uint, page, limit int) ([]model.Product, int64, error)
}

type productRepo struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db}
}

func (r *productRepo) Create(p *model.Product) error {
	return r.db.Create(p).Error
}

func (r *productRepo) FindAll() ([]model.Product, error) {
	var products []model.Product
	err := r.db.Preload("Category").Order("name ASC").Find(&products).Error
	return products, err
}

func (r *productRepo) FindFiltered(categoryID *uint, page int, limit int) ([]model.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	tx := r.db.Model(&model.Product{})
	if categoryID != nil {
		tx = tx.Where("category_id = ?", *categoryID)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []model.Product
	err := tx.
		Preload("Category").
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error

	return items, total, err
}

func (r *productRepo) FindByID(id uint) (*model.Product, error) {
	var product model.Product
	err := r.db.Preload("Category").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepo) Update(p *model.Product) error {
	return r.db.Save(p).Error
}

func (r *productRepo) Delete(id uint) error {
	return r.db.Delete(&model.Product{}, id).Error
}
