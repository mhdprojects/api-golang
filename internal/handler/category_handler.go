package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"mhdprojects.com/go-backend-projects/internal/model"
	"mhdprojects.com/go-backend-projects/internal/service"
)

type CategoryHandler struct {
	svc   service.CategoryService
	audit service.AuditService
}

func NewCategoryHandler(s service.CategoryService, a service.AuditService) *CategoryHandler {
	return &CategoryHandler{svc: s, audit: a}
}

func (h *CategoryHandler) RegisterRoutes(r *gin.RouterGroup) {
	v1 := r.Group("/categories")
	{
		v1.POST("/", h.Create)
		v1.GET("/", h.GetAll)
		v1.GET("/:id", h.GetById)
		v1.PUT("/:id", h.Update)
		v1.DELETE("/:id", h.Delete)
	}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var input model.Category

	if err := c.ShouldBindBodyWithJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	if err := h.svc.Create(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "CREATE", "Category", input.ID, "Created Category "+input.Name)

	c.JSON(http.StatusCreated, input)
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
	categories, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

func (h *CategoryHandler) GetById(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	category, err := h.svc.GetById(uint(id))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, category)
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var input model.Category

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	category, err := h.svc.Update(uint(id), &input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "UPDATE", "Category", uint(id), "Updated Category "+input.Name)

	c.JSON(http.StatusOK, category)

}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "DELETE", "Category", uint(id), "Deleted Category ")

	c.Status(http.StatusNoContent)
}
