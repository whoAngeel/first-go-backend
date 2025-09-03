package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Services ServicesConfig `mapstructure:"services"`
	App      AppConfig      `mapstructure:"app"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"name"`
	SSLMode  string `mapstructure:"sslmode"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type ServicesConfig struct {
	HotelServicePort   int    `mapstructure:"hotel_service_port"`
	CatalogServicePort int    `mapstructure:"catalog_service_port"`
	HotelServiceUrl    string `mapstructure:"hotel_service_url"`
}

type AppConfig struct {
	Environment         string        `mapstructure:"environment"`
	LogLevel            string        `mapstructure:"log_level"`
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval"`
}

func Load() (*Config, error) {
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	// mapear variable de entorno a estructura
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.user", "DB_USER")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.dbname", "DB_NAME")
	viper.BindEnv("database.sslmode", "DB_SSL_MODE")

	viper.BindEnv("redis.host", "REDIS_HOST")
	viper.BindEnv("redis.port", "REDIS_PORT")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")
	viper.BindEnv("redis.db", "REDIS_DB")

	viper.BindEnv("services.hotel_service_port", "HOTEL_SERVICE_PORT")
	viper.BindEnv("services.catalog_service_port", "CATALOG_SERVICE_PORT")
	viper.BindEnv("services.hotel_service_url", "HOTEL_SERVICE_URL")

	viper.BindEnv("app.environment", "APP_ENV")
	viper.BindEnv("app.log_level", "LOG_LEVEL")
	viper.BindEnv("app.health_check_interval", "HEALTH_CHECK_INTERVAL")

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}
	return &config, nil
}
