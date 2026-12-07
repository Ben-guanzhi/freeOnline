package models

// SqlRequest SQL请求模型
type SqlRequest struct {
	SQL          string `json:"sql"`
	DatabaseType string `json:"database_type"` // mysql, oracle, postgres, sqlite, sqlserver
}

// ValidationResult SQL验证结果
type ValidationResult struct {
	Valid   bool   `json:"valid"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ExecutionResult SQL执行结果
type ExecutionResult struct {
	Code    int                      `json:"code"`
	Columns []string                 `json:"columns"`
	Data    []map[string]interface{} `json:"data"`
	Error   string                   `json:"error"`
}

// TableInfo 表信息
type TableInfo struct {
	Name   string       `json:"name"`
	Label  string       `json:"label"`
	Fields []TableField `json:"fields"`
}

// TableField 表字段信息
type TableField struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

// ColumnInfo 列信息
type ColumnInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	IsNullable   string `json:"is_nullable"`
	DefaultValue string `json:"default_value"`
	Comment      string `json:"comment"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Status   string `json:"status"`
}
