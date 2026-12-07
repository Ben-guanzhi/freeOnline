package config

import (
	"database/sql"
	"log"
	"os"
	"strconv"

	"report-config/services"
)

// Config 应用配置
type Config struct {
	Port          int
	CORSOrigins   []string
	DBHost        string
	DBPort        int
	DBUser        string
	DBPassword    string
	DBName        string
	configService *services.ConfigService
}

// LoadConfig 加载配置
func LoadConfig() *Config {
	port := 8083
	if portStr := os.Getenv("PORT"); portStr != "" {
		if p, err := strconv.Atoi(portStr); err == nil {
			port = p
		}
	}

	dbPort := 3306
	if dbPortStr := os.Getenv("DB_PORT"); dbPortStr != "" {
		if p, err := strconv.Atoi(dbPortStr); err == nil {
			dbPort = p
		}
	}

	return &Config{
		Port:        port,
		CORSOrigins: []string{"http://localhost:3000", "http://localhost:3001", "http://localhost:3003"},
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      dbPort,
		DBUser:      getEnv("DB_USER", "admin"),
		DBPassword:  getEnv("DB_PASSWORD", "#admin2026."),
		DBName:      getEnv("DB_NAME", "report_config"),
	}
}

// GetConfig 获取配置实例
func GetConfig() *Config {
	config := LoadConfig()
	log.Printf("配置加载完成: 端口=%d, 数据库=%s:%d/%s", config.Port, config.DBHost, config.DBPort, config.DBName)
	return config
}

// InitConfigService 初始化配置服务
func (c *Config) InitConfigService(db *sql.DB) {
	c.configService = services.NewConfigService(db)
	// 从数据库加载配置
	c.loadFromDatabase()
}

// loadFromDatabase 从数据库加载配置
func (c *Config) loadFromDatabase() {
	if c.configService == nil {
		log.Println("配置服务未初始化，使用默认配置")
		return
	}

	// 从数据库加载配置
	c.Port = c.configService.GetIntConfig("port", c.Port)
	c.CORSOrigins = c.configService.GetStringSliceConfig("cors_origins", c.CORSOrigins)
	c.DBHost = c.configService.GetConfig("db_host", c.DBHost)
	c.DBPort = c.configService.GetIntConfig("db_port", c.DBPort)
	c.DBUser = c.configService.GetConfig("db_user", c.DBUser)
	c.DBPassword = c.configService.GetConfig("db_password", c.DBPassword)
	c.DBName = c.configService.GetConfig("db_name", c.DBName)

	log.Printf("从数据库加载配置完成: 端口=%d, 数据库=%s:%d/%s", c.Port, c.DBHost, c.DBPort, c.DBName)
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
