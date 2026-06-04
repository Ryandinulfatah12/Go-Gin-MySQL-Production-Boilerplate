package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"boilerplate-gin-mysql/config"
	"boilerplate-gin-mysql/internal/app"
	"boilerplate-gin-mysql/internal/bootstrap"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	log, err := bootstrap.NewLogger(cfg)
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = log.Sync()
	}()

	bootstrap.RegisterValidator()

	db, err := bootstrap.NewDatabase(bootstrap.DBConfig{
		Host:                   cfg.DBHost,
		Port:                   cfg.DBPort,
		User:                   cfg.DBUser,
		Password:               cfg.DBPassword,
		Name:                   cfg.DBName,
		ParseTime:              cfg.DBParseTime,
		Loc:                    cfg.DBLoc,
		MaxOpenConns:           cfg.DBMaxOpenConns,
		MaxIdleConns:           cfg.DBMaxIdleConns,
		ConnMaxLifetimeMinutes: cfg.DBConnMaxLifetimeMinutes,
		ConnMaxIdleTimeMinutes: cfg.DBConnMaxIdleTimeMinutes,
	}, log)
	if err != nil {
		log.Fatal("failed to initialize database", zap.Error(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("failed to get sql database", zap.Error(err))
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Error("failed to close database", zap.Error(err))
		}
	}()

	router := app.New(cfg, db, log)
	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:  time.Duration(cfg.IdleTimeoutSeconds) * time.Second,
	}

	go func() {
		log.Info("server starting",
			zap.String("addr", server.Addr),
			zap.String("version", Version),
			zap.String("commit", Commit),
			zap.String("build_time", BuildTime),
		)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.ShutdownTimeoutSeconds)*time.Second)
	defer cancel()

	log.Info("server shutting down")
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown", zap.Error(err))
	}
	log.Info("server stopped")
}
