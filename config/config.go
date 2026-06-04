package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppName  string
	AppEnv   string
	AppPort  string
	AppDebug bool

	DBHost                   string
	DBPort                   string
	DBUser                   string
	DBPassword               string
	DBName                   string
	DBParseTime              bool
	DBLoc                    string
	DBMaxOpenConns           int
	DBMaxIdleConns           int
	DBConnMaxLifetimeMinutes int
	DBConnMaxIdleTimeMinutes int

	JWTSecret         string
	JWTExpiresMinutes int

	CORSAllowedOrigins []string

	ReadTimeoutSeconds     int
	WriteTimeoutSeconds    int
	IdleTimeoutSeconds     int
	ShutdownTimeoutSeconds int
	RequestTimeoutSeconds  int

	LogLevel string
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return Config{}, err
		}
	}

	return Config{
		AppName:  v.GetString("APP_NAME"),
		AppEnv:   v.GetString("APP_ENV"),
		AppPort:  v.GetString("APP_PORT"),
		AppDebug: v.GetBool("APP_DEBUG"),

		DBHost:                   v.GetString("DB_HOST"),
		DBPort:                   v.GetString("DB_PORT"),
		DBUser:                   v.GetString("DB_USER"),
		DBPassword:               v.GetString("DB_PASSWORD"),
		DBName:                   v.GetString("DB_NAME"),
		DBParseTime:              v.GetBool("DB_PARSE_TIME"),
		DBLoc:                    v.GetString("DB_LOC"),
		DBMaxOpenConns:           v.GetInt("DB_MAX_OPEN_CONNS"),
		DBMaxIdleConns:           v.GetInt("DB_MAX_IDLE_CONNS"),
		DBConnMaxLifetimeMinutes: v.GetInt("DB_CONN_MAX_LIFETIME_MINUTES"),
		DBConnMaxIdleTimeMinutes: v.GetInt("DB_CONN_MAX_IDLE_TIME_MINUTES"),

		JWTSecret:         v.GetString("JWT_SECRET"),
		JWTExpiresMinutes: v.GetInt("JWT_EXPIRES_MINUTES"),

		CORSAllowedOrigins: splitCSV(v.GetString("CORS_ALLOWED_ORIGINS")),

		ReadTimeoutSeconds:     v.GetInt("READ_TIMEOUT_SECONDS"),
		WriteTimeoutSeconds:    v.GetInt("WRITE_TIMEOUT_SECONDS"),
		IdleTimeoutSeconds:     v.GetInt("IDLE_TIMEOUT_SECONDS"),
		ShutdownTimeoutSeconds: v.GetInt("SHUTDOWN_TIMEOUT_SECONDS"),
		RequestTimeoutSeconds:  v.GetInt("REQUEST_TIMEOUT_SECONDS"),

		LogLevel: v.GetString("LOG_LEVEL"),
	}, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_NAME", "gin-mysql-api")
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_PORT", "8080")
	v.SetDefault("APP_DEBUG", true)
	v.SetDefault("DB_HOST", "127.0.0.1")
	v.SetDefault("DB_PORT", "3306")
	v.SetDefault("DB_USER", "root")
	v.SetDefault("DB_PASSWORD", "root")
	v.SetDefault("DB_NAME", "app_db")
	v.SetDefault("DB_PARSE_TIME", true)
	v.SetDefault("DB_LOC", "Local")
	v.SetDefault("DB_MAX_OPEN_CONNS", 50)
	v.SetDefault("DB_MAX_IDLE_CONNS", 10)
	v.SetDefault("DB_CONN_MAX_LIFETIME_MINUTES", 30)
	v.SetDefault("DB_CONN_MAX_IDLE_TIME_MINUTES", 10)
	v.SetDefault("JWT_SECRET", "change-this-secret")
	v.SetDefault("JWT_EXPIRES_MINUTES", 60)
	v.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:5173")
	v.SetDefault("READ_TIMEOUT_SECONDS", 10)
	v.SetDefault("WRITE_TIMEOUT_SECONDS", 10)
	v.SetDefault("IDLE_TIMEOUT_SECONDS", 60)
	v.SetDefault("SHUTDOWN_TIMEOUT_SECONDS", 10)
	v.SetDefault("REQUEST_TIMEOUT_SECONDS", 10)
	v.SetDefault("LOG_LEVEL", "info")
}

func splitCSV(value string) []string {
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}

	return result
}
