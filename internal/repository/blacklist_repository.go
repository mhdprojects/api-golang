package repository

import (
	"time"

	"gorm.io/gorm"
	"mhdprojects.com/go-backend-projects/internal/model"
)

type BlacklistRepository interface {
	Add(token string, exp time.Time) error
	IsBlacklisted(token string) (bool, error)
}

type blacklistRepo struct{ db *gorm.DB }

func NewBlacklistRepository(db *gorm.DB) BlacklistRepository { return &blacklistRepo{db} }

func (r *blacklistRepo) Add(token string, exp time.Time) error {
	return r.db.Create(&model.BlacklistedToken{Token: token, ExpiresAt: exp}).Error
}

func (r *blacklistRepo) IsBlacklisted(token string) (bool, error) {
	var cnt int64
	if err := r.db.Model(&model.BlacklistedToken{}).
		Where("token = ? AND expires_at > ?", token, time.Now()).
		Count(&cnt).Error; err != nil {
		return false, err
	}
	return cnt > 0, nil
}
