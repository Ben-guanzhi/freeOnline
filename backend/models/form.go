package models

import (
	"time"
)

// Form 表单模型
type Form struct {
	ID          string    `json:"id"`
	FormName    string    `json:"formName"`
	FormCode    string    `json:"formCode"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // 状态：active, inactive
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// FormField 表单字段模型
type FormField struct {
	ID          string    `json:"id"`
	FormID      string    `json:"formId"`
	FieldName   string    `json:"fieldName"`
	FieldLabel  string    `json:"fieldLabel"`
	FieldType   string    `json:"fieldType"`   // 字段类型：input, select, radio, checkbox, textarea, date, time, datetime, number, file, image
	FieldValue  string    `json:"fieldValue"`  // 默认值
	Placeholder string    `json:"placeholder"` // 占位符
	Required    bool      `json:"required"`    // 是否必填
	Readonly    bool      `json:"readonly"`    // 是否只读
	Disabled    bool      `json:"disabled"`    // 是否禁用
	Sort        int       `json:"sort"`        // 排序
	Options     string    `json:"options"`     // 选项，JSON格式
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// FormData 表单数据模型
type FormData struct {
	ID        string    `json:"id"`
	FormID    string    `json:"formId"`
	FormCode  string    `json:"formCode"`
	Data      string    `json:"data"` // 表单数据，JSON格式
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
