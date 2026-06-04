package app

import (
	"time"

	"boilerplate-gin-mysql/config"
	"boilerplate-gin-mysql/internal/middleware"
	"boilerplate-gin-mysql/internal/route"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func New(cfg config.Config, db *gorm.DB, log *zap.Logger) *gin.Engine {
	router := gin.New()

	router.Use(middleware.RequestID())
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	router.Use(middleware.Timeout(time.Duration(cfg.RequestTimeoutSeconds) * time.Second))
	router.Use(middleware.AccessLog(log))
	router.Use(middleware.Recovery(log, cfg.AppDebug && cfg.AppEnv != "production"))
	router.Use(middleware.ErrorHandler(log, cfg.AppDebug && cfg.AppEnv != "production"))

	route.Register(router, db, cfg, log)

	return router
}
