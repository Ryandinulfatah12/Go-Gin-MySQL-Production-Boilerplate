package route

import (
	"context"
	"net/http"
	"time"

	"boilerplate-gin-mysql/config"
	"boilerplate-gin-mysql/internal/domain/user"
	"boilerplate-gin-mysql/internal/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Register(router *gin.Engine, db *gorm.DB, cfg config.Config, _ *zap.Logger) {
	userRepo := user.NewGormRepository(db)
	userService := user.NewService(userRepo, user.ServiceConfig{
		JWTSecret:         cfg.JWTSecret,
		JWTExpiresMinutes: cfg.JWTExpiresMinutes,
	})
	userHandler := user.NewHandler(userService)

	router.GET("/healthz", func(c *gin.Context) {
		response.OK(c, http.StatusOK, "ok", gin.H{"status": "healthy"}, nil)
	})

	router.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, "database unavailable", nil)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			response.Error(c, http.StatusServiceUnavailable, "database unavailable", nil)
			return
		}

		response.OK(c, http.StatusOK, "ok", gin.H{"status": "ready"}, nil)
	})

	v1 := router.Group("/api/v1")

	authRoutes := v1.Group("/auth")
	authRoutes.POST("/register", userHandler.Register)
	authRoutes.POST("/login", userHandler.Login)

	userRoutes := v1.Group("/users")
	userRoutes.POST("", userHandler.Create)
	userRoutes.GET("", userHandler.List)
	userRoutes.GET("/:id", userHandler.Get)
	userRoutes.PUT("/:id", userHandler.Update)
	userRoutes.DELETE("/:id", userHandler.Delete)
}
