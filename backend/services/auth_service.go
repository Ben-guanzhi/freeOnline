package services

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"time"

	"report-config/models"
)

// AuthService 认证服务
type AuthService struct {
	db *DBService
}

// NewAuthService 创建认证服务实例
func NewAuthService(db *DBService) *AuthService {
	return &AuthService{db: db}
}

// InitAuthTables 初始化认证相关表结构
func (s *AuthService) InitAuthTables() error {
	// 创建用户表
	userTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(36) PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		password VARCHAR(100) NOT NULL,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100),
		phone VARCHAR(20),
		status VARCHAR(20) DEFAULT 'active',
		role VARCHAR(20) DEFAULT 'user',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	);
	`

	// 创建角色表
	roleTableSQL := `
	CREATE TABLE IF NOT EXISTS roles (
		id VARCHAR(36) PRIMARY KEY,
		role_name VARCHAR(50) UNIQUE NOT NULL,
		description VARCHAR(200),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	);
	`

	// 创建权限表
	permissionTableSQL := `
	CREATE TABLE IF NOT EXISTS permissions (
		id VARCHAR(36) PRIMARY KEY,
		permission_name VARCHAR(50) UNIQUE NOT NULL,
		description VARCHAR(200),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	);
	`

	// 创建角色权限关联表
	rolePermissionTableSQL := `
	CREATE TABLE IF NOT EXISTS role_permissions (
		id VARCHAR(36) PRIMARY KEY,
		role_id VARCHAR(36) NOT NULL,
		permission_id VARCHAR(36) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (role_id) REFERENCES roles(id),
		FOREIGN KEY (permission_id) REFERENCES permissions(id)
	);
	`

	// 创建用户角色关联表
	userRoleTableSQL := `
	CREATE TABLE IF NOT EXISTS user_roles (
		id VARCHAR(36) PRIMARY KEY,
		user_id VARCHAR(36) NOT NULL,
		role_id VARCHAR(36) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (role_id) REFERENCES roles(id)
	);
	`

	// 执行SQL语句
	queries := []string{userTableSQL, roleTableSQL, permissionTableSQL, rolePermissionTableSQL, userRoleTableSQL}
	for _, query := range queries {
		_, err := s.db.Exec(query)
		if err != nil {
			return err
		}
	}

	// 初始化默认角色
	s.initDefaultRoles()

	// 初始化默认权限
	s.initDefaultPermissions()

	// 初始化默认用户
	s.initDefaultUser()

	return nil
}

// initDefaultRoles 初始化默认角色
func (s *AuthService) initDefaultRoles() error {
	roles := []models.Role{
		{ID: "1", RoleName: "admin", Description: "管理员角色"},
		{ID: "2", RoleName: "user", Description: "普通用户角色"},
	}

	for _, role := range roles {
		var count int
		err := s.db.QueryRow("SELECT COUNT(*) FROM roles WHERE role_name = ?", role.RoleName).Scan(&count)
		if err != nil {
			return err
		}

		if count == 0 {
			_, err = s.db.Exec(
				"INSERT INTO roles (id, role_name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
				role.ID, role.RoleName, role.Description, time.Now(), time.Now(),
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// initDefaultPermissions 初始化默认权限
func (s *AuthService) initDefaultPermissions() error {
	permissions := []models.Permission{
		{ID: "1", PermissionName: "report:list", Description: "查看报表列表"},
		{ID: "2", PermissionName: "report:add", Description: "新增报表"},
		{ID: "3", PermissionName: "report:edit", Description: "编辑报表"},
		{ID: "4", PermissionName: "report:delete", Description: "删除报表"},
		{ID: "5", PermissionName: "datasource:list", Description: "查看数据源列表"},
		{ID: "6", PermissionName: "datasource:add", Description: "新增数据源"},
		{ID: "7", PermissionName: "datasource:edit", Description: "编辑数据源"},
		{ID: "8", PermissionName: "datasource:delete", Description: "删除数据源"},
		{ID: "9", PermissionName: "user:list", Description: "查看用户列表"},
		{ID: "10", PermissionName: "user:add", Description: "新增用户"},
		{ID: "11", PermissionName: "user:edit", Description: "编辑用户"},
		{ID: "12", PermissionName: "user:delete", Description: "删除用户"},
	}

	for _, permission := range permissions {
		var count int
		err := s.db.QueryRow("SELECT COUNT(*) FROM permissions WHERE permission_name = ?", permission.PermissionName).Scan(&count)
		if err != nil {
			return err
		}

		if count == 0 {
			_, err = s.db.Exec(
				"INSERT INTO permissions (id, permission_name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
				permission.ID, permission.PermissionName, permission.Description, time.Now(), time.Now(),
			)
			if err != nil {
				return err
			}
		}
	}

	// 为管理员角色分配所有权限
	_, err := s.db.Exec(
		"INSERT IGNORE INTO role_permissions (id, role_id, permission_id, created_at) VALUES (?, ?, ?, ?)",
		"1", "1", "1", time.Now(),
	)
	if err != nil {
		return err
	}

	// 为普通用户分配基础权限
	_, err = s.db.Exec(
		"INSERT IGNORE INTO role_permissions (id, role_id, permission_id, created_at) VALUES (?, ?, ?, ?)",
		"2", "2", "1", time.Now(),
	)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(
		"INSERT IGNORE INTO role_permissions (id, role_id, permission_id, created_at) VALUES (?, ?, ?, ?)",
		"3", "2", "5", time.Now(),
	)
	if err != nil {
		return err
	}

	return nil
}

// initDefaultUser 初始化默认用户
func (s *AuthService) initDefaultUser() error {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", "admin").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		// 创建默认管理员用户
		_, err = s.db.Exec(
			"INSERT INTO users (id, username, password, name, email, phone, status, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			"1", "admin", s.hashPassword("admin123"), "管理员", "admin@example.com", "13800138000", "active", "admin", time.Now(), time.Now(),
		)
		if err != nil {
			return err
		}

		// 为默认管理员分配管理员角色
		_, err = s.db.Exec(
			"INSERT INTO user_roles (id, user_id, role_id, created_at) VALUES (?, ?, ?, ?)",
			"1", "1", "1", time.Now(),
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// Login 用户登录
func (s *AuthService) Login(username, password string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		"SELECT id, username, password, name, email, phone, status, role, created_at, updated_at FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Name, &user.Email, &user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if user.Password != s.hashPassword(password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errors.New("用户已被禁用")
	}

	return &user, nil
}

// Register 用户注册
func (s *AuthService) Register(username, password, name, email, phone string) (*models.User, error) {
	// 检查用户名是否已存在
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	if err != nil {
		return nil, err
	}

	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	// 创建新用户
	userID := time.Now().Format("20060102150405")
	_, err = s.db.Exec(
		"INSERT INTO users (id, username, password, name, email, phone, status, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		userID, username, s.hashPassword(password), name, email, phone, "active", "user", time.Now(), time.Now(),
	)
	if err != nil {
		return nil, err
	}

	// 为新用户分配普通用户角色
	_, err = s.db.Exec(
		"INSERT INTO user_roles (id, user_id, role_id, created_at) VALUES (?, ?, ?, ?)",
		time.Now().Format("20060102150405"), userID, "2", time.Now(),
	)
	if err != nil {
		return nil, err
	}

	// 返回新创建的用户
	var user models.User
	err = s.db.QueryRow(
		"SELECT id, username, password, name, email, phone, status, role, created_at, updated_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Name, &user.Email, &user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByID 根据ID获取用户
func (s *AuthService) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		"SELECT id, username, password, name, email, phone, status, role, created_at, updated_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Name, &user.Email, &user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetAllUsers 获取所有用户
func (s *AuthService) GetAllUsers() ([]models.User, error) {
	rows, err := s.db.Query(
		"SELECT id, username, password, name, email, phone, status, role, created_at, updated_at FROM users",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.Name, &user.Email, &user.Phone, &user.Status, &user.Role, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// CheckPermission 检查用户是否有指定权限
func (s *AuthService) CheckPermission(userID, permissionName string) (bool, error) {
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(*)
		FROM users u
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN role_permissions rp ON ur.role_id = rp.role_id
		JOIN permissions p ON rp.permission_id = p.id
		WHERE u.id = ? AND p.permission_name = ?
	`, userID, permissionName).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// hashPassword 对密码进行哈希处理
func (s *AuthService) hashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}
