package models

import "time"

// Report 报表结构体
type Report struct {
	ID         string      `json:"id"`
	Code       string      `json:"code"`
	Name       string      `json:"name"`
	DataSource string      `json:"dataSource"`
	SQL        string      `json:"sql"`
	Details    []Detail    `json:"details"`
	Params     []Param     `json:"params"`
	CreatedAt  time.Time   `json:"createdAt"`
	UpdatedAt  time.Time   `json:"updatedAt"`
}

// Detail 配置明细结构体
type Detail struct {
	FieldName   string `json:"fieldName"`
	DisplayName string `json:"displayName"`
}

// Param 参数结构体
type Param struct {
	ParamName    string `json:"paramName"`
	ParamType    string `json:"paramType"`
	DefaultValue string `json:"defaultValue"`
}