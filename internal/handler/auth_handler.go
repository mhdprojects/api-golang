package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"mhdprojects.com/go-backend-projects/internal/repository"
	"mhdprojects.com/go-backend-projects/internal/service"
)

type AuthHandler struct {
	auth  service.AuthService
	audit service.AuditService
}

func NewAuthHandler(a service.AuthService, au service.AuditService) *AuthHandler {
	return &AuthHandler{auth: a, audit: au}
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine, jwtSecret string, br repository.BlacklistRepository) {
	v1 := r.Group("/v1/auth")
	{
		v1.POST("/register", h.Register)
		v1.POST("/login", h.Login)
		v1.POST("/refresh", h.Refresh)
		v1.POST("/logout", AuthMiddleware(jwtSecret, br), h.Logout)
		v1.GET("/me", AuthMiddleware(jwtSecret, br), h.Me)
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var in struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.auth.Register(in.Name, in.Email, in.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	at, rt, user, err := h.auth.Login(in.Email, in.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	userID := user.ID
	h.audit.Log(c, userID, "LOGIN", "User", userID, "User logged in")

	c.JSON(200, gin.H{"access_token": at, "refresh_token": rt, "user": user})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var in struct{ RefreshToken string }
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	at, rt, err := h.auth.Refresh(in.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"access_token": at, "refresh_token": rt})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	hdr := c.GetHeader("Authorization")
	raw := strings.TrimPrefix(hdr, "Bearer ")
	if err := h.auth.Logout(raw); err != nil {
		c.JSON(500, gin.H{"error": "failed to logout"})
		return
	}

	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "LOGOUT", "User", userID, "User logged out")

	c.JSON(200, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":    c.GetUint("user_id"),
		"name":  c.GetString("name"),
		"email": c.GetString("email"),
	})
}
