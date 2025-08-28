package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"mhdprojects.com/go-backend-projects/internal/config"
	"mhdprojects.com/go-backend-projects/internal/db"
	"mhdprojects.com/go-backend-projects/internal/handler"
	"mhdprojects.com/go-backend-projects/internal/repository"
	"mhdprojects.com/go-backend-projects/internal/service"
)

func main() {
	cfg := config.Load()
	fmt.Println("ENV:", cfg.Env)

	// Connect + AutoMigrate
	database := db.New(cfg)

	auditRepo := repository.NewAuditRepository(database)
	auditSvc := service.NewAuditService(auditRepo)

	// init User
	blRepo := repository.NewBlacklistRepository(database)
	userRepo := repository.NewUserRepository(database)
	authSvc := service.NewAuthService(userRepo, blRepo, cfg.JWTSecret, cfg.JWTAccessTTLMin, cfg.JWTRefreshTTLHrs)
	authH := handler.NewAuthHandler(authSvc, auditSvc)

	// Init Category
	catRepo := repository.NewCategoryRepository(database)
	catSvc := service.NewCategoryRepository(catRepo)
	catH := handler.NewCategoryHandler(catSvc, auditSvc)

	// Init Products
	prodRepo := repository.NewProductRepository(database)
	prodSvc := service.NewProductService(prodRepo, catRepo)
	prodH := handler.NewProductHandler(prodSvc, auditSvc)

	// Register Routes
	r := gin.Default()
	authH.RegisterRoutes(r, cfg.JWTSecret, blRepo)

	api := r.Group("/v1")
	api.Use(handler.AuthMiddleware(cfg.JWTSecret, blRepo))
	{
		prodH.RegisterRoutes(api)
		catH.RegisterRoutes(api)
	}

	addr := ":" + cfg.Port
	fmt.Println("Server running at", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
