package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"mhdprojects.com/go-backend-projects/internal/model"
	"mhdprojects.com/go-backend-projects/internal/service"
)

type ProductHandler struct {
	svc   service.ProductService
	audit service.AuditService
}

func NewProductHandler(s service.ProductService, a service.AuditService) *ProductHandler {
	return &ProductHandler{svc: s, audit: a}
}

func (h *ProductHandler) RegisterRoutes(r *gin.RouterGroup) {
	v1 := r.Group("/products")
	{
		v1.POST("/", h.Create)
		v1.GET("/", h.GetAll)
		v1.GET("/:id", h.GetByID)
		v1.PUT("/:id", h.Update)
		v1.DELETE("/:id", h.Delete)
	}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var input model.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.Create(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "CREATE", "Product", input.ID, "Created product "+input.Name)

	c.JSON(http.StatusCreated, input)
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	var (
		page, _  = strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	)

	var catID *uint
	if s := c.Query("category_id"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			u := uint(v)
			catID = &u
		}
	}

	items, total, err := h.svc.GetFiltered(service.ProductFilter{
		CategoryID: catID,
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       items,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"total_page": (total + int64(limit) - 1) / int64(limit),
	})
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := h.svc.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var input model.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	product, err := h.svc.Update(uint(id), &input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "UPDATE", "Product", uint(id), "Updated product "+input.Name)

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	userID := c.GetUint("user_id")
	h.audit.Log(c, userID, "DELETE", "Product", uint(id), "Deleted product ")

	c.Status(http.StatusNoContent)
}
