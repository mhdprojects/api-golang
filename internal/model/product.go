package model

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	SKU        string         `gorm:"uniqueIndex;not null" json:"sku"`
	Name       string         `gorm:"not null" json:"name"`
	Price      int64          `gorm:"not null;default:0" json:"price"`
	Stock      int64          `gorm:"not null;default:0" json:"stock"`
	CategoryID uint           `gorm:"index" json:"category_id,omitempty"`
	Category   Category       `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"  json:"category,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
