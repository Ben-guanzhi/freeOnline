package services

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

// DBService 数据库服务
type DBService struct {
	db *sql.DB
}

// NewDBService 创建数据库服务实例
func NewDBService(host string, port int, user string, password string, dbname string) (*DBService, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, dbname)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// 测试连接
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	log.Println("数据库连接成功")

	return &DBService{db: db}, nil
}

// GetDB 获取数据库连接
func (s *DBService) GetDB() *sql.DB {
	return s.db
}

// Exec 执行SQL语句
func (s *DBService) Exec(query string, args ...interface{}) (sql.Result, error) {
	return s.db.Exec(query, args...)
}

// Query 执行查询语句
func (s *DBService) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return s.db.Query(query, args...)
}

// QueryRow 执行单行查询
func (s *DBService) QueryRow(query string, args ...interface{}) *sql.Row {
	return s.db.QueryRow(query, args...)
}

// Close 关闭数据库连接
func (s *DBService) Close() error {
	return s.db.Close()
}
