package repository

import (
	"gorm.io/gorm"
	"mhdprojects.com/go-backend-projects/internal/model"
)

type AuditRepository interface {
	Log(entry *model.AuditLog) error
}

type auditRepo struct{ db *gorm.DB }

func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepo{db}
}

func (r *auditRepo) Log(entry *model.AuditLog) error {
	return r.db.Create(entry).Error
}
