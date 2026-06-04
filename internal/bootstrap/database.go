package bootstrap

import (
	"context"
	"net"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	gormMysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBConfig struct {
	Host                   string
	Port                   string
	User                   string
	Password               string
	Name                   string
	ParseTime              bool
	Loc                    string
	MaxOpenConns           int
	MaxIdleConns           int
	ConnMaxLifetimeMinutes int
	ConnMaxIdleTimeMinutes int
}

func NewDatabase(cfg DBConfig, log *zap.Logger) (*gorm.DB, error) {
	location, err := time.LoadLocation(cfg.Loc)
	if err != nil {
		return nil, err
	}

	dsnConfig := mysqlDriver.Config{
		User:      cfg.User,
		Passwd:    cfg.Password,
		Net:       "tcp",
		Addr:      net.JoinHostPort(cfg.Host, cfg.Port),
		DBName:    cfg.Name,
		ParseTime: cfg.ParseTime,
		Loc:       location,
		Params: map[string]string{
			"charset": "utf8mb4",
		},
	}
	dsn := dsnConfig.FormatDSN()

	gormLogger := logger.Default.LogMode(logger.Warn)
	db, err := gorm.Open(gormMysql.Open(dsn), &gorm.Config{
		Logger:                 gormLogger,
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeMinutes) * time.Minute)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTimeMinutes) * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, err
	}

	log.Info("database connected", zap.String("database", cfg.Name))

	return db, nil
}
