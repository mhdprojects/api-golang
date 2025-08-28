package service

import (
	"time"

	"github.com/gin-gonic/gin"
	"mhdprojects.com/go-backend-projects/internal/model"
	"mhdprojects.com/go-backend-projects/internal/repository"
)

type AuditService interface {
	Log(c *gin.Context, userID uint, action, entity string, entityID uint, details string)
}

type auditService struct {
	repo repository.AuditRepository
}

func NewAuditService(r repository.AuditRepository) AuditService {
	return &auditService{repo: r}
}

func (s *auditService) Log(c *gin.Context, userID uint, action, entity string, entityID uint, details string) {
	_ = s.repo.Log(&model.AuditLog{
		UserID:    userID,
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Details:   details,
		IP:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		CreatedAt: time.Now(),
	})
}
