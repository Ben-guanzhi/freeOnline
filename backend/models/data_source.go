package models

import "time"

// DataSource 数据源配置
type DataSource struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	DBType      string    `json:"dbType"` // 数据库类型：mysql, postgresql, oracle, sqlserver等
	URL         string    `json:"url"`
	Username    string    `json:"username"`
	Password    string    `json:"password"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
