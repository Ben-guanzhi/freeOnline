package services

import (
	"database/sql"
	"log"
	"strconv"
	"strings"
	"time"
)

// ConfigService 配置服务
type ConfigService struct {
	db *sql.DB
}

// NewConfigService 创建配置服务实例
func NewConfigService(db *sql.DB) *ConfigService {
	return &ConfigService{
		db: db,
	}
}

// GetConfig 获取配置值
func (s *ConfigService) GetConfig(key, defaultValue string) string {
	var value string
	err := s.db.QueryRow("SELECT value FROM configs WHERE key_name = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return defaultValue
	}
	if err != nil {
		log.Printf("获取配置 %s 失败: %v, 使用默认值", key, err)
		return defaultValue
	}
	return value
}

// GetIntConfig 获取整型配置值
func (s *ConfigService) GetIntConfig(key string, defaultValue int) int {
	valueStr := s.GetConfig(key, strconv.Itoa(defaultValue))
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("解析配置 %s 失败: %v, 使用默认值", key, err)
		return defaultValue
	}
	return value
}

// GetStringSliceConfig 获取字符串切片配置值
func (s *ConfigService) GetStringSliceConfig(key string, defaultValue []string) []string {
	valueStr := s.GetConfig(key, strings.Join(defaultValue, ","))
	if valueStr == "" {
		return defaultValue
	}
	return strings.Split(valueStr, ",")
}

// UpdateConfig 更新配置值
func (s *ConfigService) UpdateConfig(key, value, description string) error {
	// 检查配置是否存在
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM configs WHERE key_name = ?", key).Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		// 更新配置
		_, err = s.db.Exec(
			"UPDATE configs SET value = ?, description = ?, updated_at = ? WHERE key_name = ?",
			value, description, time.Now(), key,
		)
	} else {
		// 插入新配置
		_, err = s.db.Exec(
			"INSERT INTO configs (id, key_name, value, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
			strconv.FormatInt(time.Now().UnixNano(), 10),
			key, value, description, time.Now(), time.Now(),
		)
	}

	return err
}
