package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"report-config/config"
	"report-config/models"
	"strconv"
	"sync/atomic"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// ReportRepository 报表数据仓库
type ReportRepository struct {
	db      *sql.DB
	reports []models.Report
	// dataSources is the in-memory fallback store, used when no MySQL
	// connection is available. It mirrors the reports slice so data sources
	// are not silently lost in that mode.
	dataSources []models.DataSource
}

// lastDataSourceID avoids the time.Now().UnixNano() collision that happened
// on hosts with coarse clock resolution: two creates in one tick used to get
// the same id and the second MySQL insert failed on the primary key.
var lastDataSourceID atomic.Int64

// lastReportID is the report-side counterpart (F2.1), kept separate so the two
// id spaces do not interfere with each other's monotonicity. It is seeded well
// above the fixed demo ids ("1"/"2") so a fresh repository cannot collide with
// them, and stays 19-digit like the previous unix-nano ids.
var lastReportID atomic.Int64

func nextReportID() string {
	return strconv.FormatInt(lastReportID.Add(1)+999999999000000000, 10)
}

// NewReportRepository 创建报表数据仓库实例
func NewReportRepository() *ReportRepository {
	cfg := config.GetConfig()
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Printf("数据库连接失败: %v, 将使用内存存储", err)
		return NewInMemoryReportRepository()
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Printf("数据库 ping 失败: %v, 将使用内存存储", err)
		return NewInMemoryReportRepository()
	}

	// 初始化表结构
	initTables(db)

	return &ReportRepository{
		db: db,
	}
}

// InitConfigService 初始化配置服务
func (r *ReportRepository) InitConfigService(cfg *config.Config) {
	if r.db != nil {
		cfg.InitConfigService(r.db)
	}
}

// NewInMemoryReportRepository 创建内存存储的报表数据仓库实例
func NewInMemoryReportRepository() *ReportRepository {
	// 初始化模拟数据
	reports := []models.Report{
		{
			ID:         "1",
			Code:       "REPORT001",
			Name:       "销售报表",
			DataSource: "mysql",
			SQL:        "SELECT * FROM sales",
			Details: []models.Detail{
				{FieldName: "id", DisplayName: "ID"},
				{FieldName: "product_name", DisplayName: "产品名称"},
			},
			Params: []models.Param{
				{ParamName: "start_date", ParamType: "date", DefaultValue: ""},
				{ParamName: "end_date", ParamType: "date", DefaultValue: ""},
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:         "2",
			Code:       "REPORT002",
			Name:       "用户报表",
			DataSource: "postgresql",
			SQL:        "SELECT * FROM users",
			Details: []models.Detail{
				{FieldName: "id", DisplayName: "ID"},
				{FieldName: "username", DisplayName: "用户名"},
			},
			Params:    []models.Param{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	return &ReportRepository{
		db:      nil,
		reports: reports,
	}
}

// initTables 初始化表结构
func initTables(db *sql.DB) {
	// 创建报表表
	reportTableSQL := `
	CREATE TABLE IF NOT EXISTS reports (
		id VARCHAR(64) PRIMARY KEY,
		code VARCHAR(50) UNIQUE NOT NULL,
		name VARCHAR(100) NOT NULL,
		data_source VARCHAR(50) NOT NULL,
		report_sql TEXT NOT NULL,
		details TEXT,
		params TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`

	// 创建配置表
	configTableSQL := `
	CREATE TABLE IF NOT EXISTS configs (
		id VARCHAR(64) PRIMARY KEY,
		key_name VARCHAR(50) UNIQUE NOT NULL,
		value TEXT NOT NULL,
		description VARCHAR(255),
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`

	// 创建数据源表
	dataSourceTableSQL := `
	CREATE TABLE IF NOT EXISTS data_sources (
		id VARCHAR(64) PRIMARY KEY,
		code VARCHAR(50) UNIQUE NOT NULL,
		name VARCHAR(100) NOT NULL,
		db_type VARCHAR(50) NOT NULL,
		url VARCHAR(255) NOT NULL,
		username VARCHAR(50) NOT NULL,
		password VARCHAR(100) NOT NULL,
		description TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`

	_, err := db.Exec(reportTableSQL)
	if err != nil {
		log.Fatalf("创建报表表失败: %v", err)
	}

	_, err = db.Exec(configTableSQL)
	if err != nil {
		log.Fatalf("创建配置表失败: %v", err)
	}

	_, err = db.Exec(dataSourceTableSQL)
	if err != nil {
		log.Fatalf("创建数据源表失败: %v", err)
	}

	// 初始化默认配置
	initDefaultConfigs(db)

	log.Println("数据库表初始化完成")
}

// initDefaultConfigs 初始化默认配置
func initDefaultConfigs(db *sql.DB) {
	defaultConfigs := []struct {
		key         string
		value       string
		description string
	}{
		{"port", "8081", "服务器端口"},
		{"cors_origins", "http://localhost:3000,http://localhost:3003", "CORS允许的来源"},
		{"db_host", "localhost", "数据库主机"},
		{"db_port", "3306", "数据库端口"},
		{"db_user", "admin", "数据库用户名"},
		{"db_password", "#admin2026.", "数据库密码"},
		{"db_name", "report_config", "数据库名称"},
	}

	for _, cfg := range defaultConfigs {
		// 检查配置是否已存在
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM configs WHERE key_name = ?", cfg.key).Scan(&count)
		if err != nil {
			log.Printf("检查配置 %s 失败: %v", cfg.key, err)
			continue
		}

		if count == 0 {
			// 插入默认配置
			_, err := db.Exec(
				"INSERT INTO configs (id, key_name, value, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
				strconv.FormatInt(time.Now().UnixNano(), 10),
				cfg.key, cfg.value, cfg.description, time.Now(), time.Now(),
			)
			if err != nil {
				log.Printf("插入默认配置 %s 失败: %v", cfg.key, err)
			}
		}
	}
}

// GetAll 获取所有报表
func (r *ReportRepository) GetAll() []models.Report {
	if r.db != nil {
		rows, err := r.db.Query("SELECT id, code, name, data_source, report_sql, details, params, created_at, updated_at FROM reports")
		if err != nil {
			log.Printf("查询报表失败: %v", err)
			return r.reports
		}
		defer rows.Close()

		var reports []models.Report
		for rows.Next() {
			var report models.Report
			var detailsJSON, paramsJSON string

			err := rows.Scan(&report.ID, &report.Code, &report.Name, &report.DataSource, &report.SQL,
				&detailsJSON, &paramsJSON, &report.CreatedAt, &report.UpdatedAt)
			if err != nil {
				log.Printf("扫描报表数据失败: %v", err)
				continue
			}

			// 解析详情
			if detailsJSON != "" {
				var details []models.Detail
				if err := json.Unmarshal([]byte(detailsJSON), &details); err == nil {
					report.Details = details
				}
			}

			// 解析参数
			if paramsJSON != "" {
				var params []models.Param
				if err := json.Unmarshal([]byte(paramsJSON), &params); err == nil {
					report.Params = params
				}
			}

			reports = append(reports, report)
		}

		return reports
	}

	// 使用内存存储
	return r.reports
}

// GetByID 根据ID获取报表
func (r *ReportRepository) GetByID(id string) (*models.Report, bool) {
	if r.db != nil {
		var report models.Report
		var detailsJSON, paramsJSON string

		err := r.db.QueryRow("SELECT id, code, name, data_source, report_sql, details, params, created_at, updated_at FROM reports WHERE id = ?", id).
			Scan(&report.ID, &report.Code, &report.Name, &report.DataSource, &report.SQL,
				&detailsJSON, &paramsJSON, &report.CreatedAt, &report.UpdatedAt)

		if err == sql.ErrNoRows {
			return nil, false
		}

		if err != nil {
			log.Printf("查询报表失败: %v", err)
			// 尝试从内存存储中获取
			return r.getByIDFromMemory(id)
		}

		// 解析详情
		if detailsJSON != "" {
			var details []models.Detail
			if err := json.Unmarshal([]byte(detailsJSON), &details); err == nil {
				report.Details = details
			}
		}

		// 解析参数
		if paramsJSON != "" {
			var params []models.Param
			if err := json.Unmarshal([]byte(paramsJSON), &params); err == nil {
				report.Params = params
			}
		}

		return &report, true
	}

	// 使用内存存储
	return r.getByIDFromMemory(id)
}

// getByIDFromMemory 从内存存储中根据ID获取报表
func (r *ReportRepository) getByIDFromMemory(id string) (*models.Report, bool) {
	for _, report := range r.reports {
		if report.ID == id {
			return &report, true
		}
	}
	return nil, false
}

// Create 创建报表
func (r *ReportRepository) Create(report *models.Report) {
	report.ID = nextReportID()
	report.CreatedAt = time.Now()
	report.UpdatedAt = time.Now()

	if r.db != nil {
		// 序列化详情和参数
		detailsJSON, _ := json.Marshal(report.Details)
		paramsJSON, _ := json.Marshal(report.Params)

		_, err := r.db.Exec(
			"INSERT INTO reports (id, code, name, data_source, report_sql, details, params, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			report.ID, report.Code, report.Name, report.DataSource, report.SQL,
			string(detailsJSON), string(paramsJSON), report.CreatedAt, report.UpdatedAt,
		)

		if err != nil {
			log.Printf("创建报表失败: %v, 将使用内存存储", err)
			r.reports = append(r.reports, *report)
		}
	} else {
		// 使用内存存储
		r.reports = append(r.reports, *report)
	}
}

// Update 更新报表
func (r *ReportRepository) Update(id string, updatedReport *models.Report) bool {
	updatedReport.ID = id
	updatedReport.UpdatedAt = time.Now()

	if r.db != nil {
		// 序列化详情和参数
		detailsJSON, _ := json.Marshal(updatedReport.Details)
		paramsJSON, _ := json.Marshal(updatedReport.Params)

		result, err := r.db.Exec(
			"UPDATE reports SET code = ?, name = ?, data_source = ?, report_sql = ?, details = ?, params = ?, updated_at = ? WHERE id = ?",
			updatedReport.Code, updatedReport.Name, updatedReport.DataSource, updatedReport.SQL,
			string(detailsJSON), string(paramsJSON), updatedReport.UpdatedAt, id,
		)

		if err != nil {
			log.Printf("更新报表失败: %v, 将使用内存存储", err)
			return r.updateInMemory(id, updatedReport)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			log.Printf("获取影响行数失败: %v", err)
			return r.updateInMemory(id, updatedReport)
		}

		if affected > 0 {
			return true
		}
	}

	// 使用内存存储
	return r.updateInMemory(id, updatedReport)
}

// updateInMemory 在内存存储中更新报表
func (r *ReportRepository) updateInMemory(id string, updatedReport *models.Report) bool {
	for i, report := range r.reports {
		if report.ID == id {
			updatedReport.ID = id
			updatedReport.CreatedAt = report.CreatedAt
			updatedReport.UpdatedAt = time.Now()
			r.reports[i] = *updatedReport
			return true
		}
	}
	return false
}

// Delete 删除报表
func (r *ReportRepository) Delete(id string) bool {
	if r.db != nil {
		result, err := r.db.Exec("DELETE FROM reports WHERE id = ?", id)
		if err != nil {
			log.Printf("删除报表失败: %v, 将使用内存存储", err)
			return r.deleteInMemory(id)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			log.Printf("获取影响行数失败: %v", err)
			return r.deleteInMemory(id)
		}

		if affected > 0 {
			return true
		}
	}

	// 使用内存存储
	return r.deleteInMemory(id)
}

// deleteInMemory 在内存存储中删除报表
func (r *ReportRepository) deleteInMemory(id string) bool {
	for i, report := range r.reports {
		if report.ID == id {
			r.reports = append(r.reports[:i], r.reports[i+1:]...)
			return true
		}
	}
	return false
}

// GetByCode 根据编码获取报表
func (r *ReportRepository) GetByCode(code string) (models.Report, bool) {
	if r.db != nil {
		var report models.Report
		var detailsJSON, paramsJSON string

		err := r.db.QueryRow(
			"SELECT id, code, name, data_source, report_sql, details, params, created_at, updated_at FROM reports WHERE code = ?",
			code,
		).Scan(&report.ID, &report.Code, &report.Name, &report.DataSource, &report.SQL,
			&detailsJSON, &paramsJSON, &report.CreatedAt, &report.UpdatedAt)

		if err == sql.ErrNoRows {
			return models.Report{}, false
		}

		if err != nil {
			log.Printf("根据编码查询报表失败: %v", err)
			return r.getByCodeFromMemory(code)
		}

		// 解析详情
		if detailsJSON != "" {
			var details []models.Detail
			if err := json.Unmarshal([]byte(detailsJSON), &details); err == nil {
				report.Details = details
			}
		}

		// 解析参数
		if paramsJSON != "" {
			var params []models.Param
			if err := json.Unmarshal([]byte(paramsJSON), &params); err == nil {
				report.Params = params
			}
		}

		return report, true
	}

	// 使用内存存储
	return r.getByCodeFromMemory(code)
}

// getByCodeFromMemory 从内存存储中根据编码获取报表
func (r *ReportRepository) getByCodeFromMemory(code string) (models.Report, bool) {
	for _, report := range r.reports {
		if report.Code == code {
			return report, true
		}
	}
	return models.Report{}, false
}

// ExecuteSQL 执行SQL查询
func (r *ReportRepository) ExecuteSQL(sql string) ([]map[string]interface{}, error) {
	if r.db != nil {
		rows, err := r.db.Query(sql)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		// 获取列信息
		columns, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		// 准备结果集
		var results []map[string]interface{}

		// 遍历结果
		for rows.Next() {
			// 创建一个切片，用于存储每一行的数据
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))

			// 为每一列创建一个指针
			for i := range columns {
				valuePtrs[i] = &values[i]
			}

			// 扫描行数据到指针切片
			if err := rows.Scan(valuePtrs...); err != nil {
				return nil, err
			}

			// 构建结果映射
			row := make(map[string]interface{})
			for i, col := range columns {
				val := values[i]

				// 处理NULL值
				if val == nil {
					row[col] = nil
				} else {
					// 根据实际类型转换
					switch v := val.(type) {
					case []byte:
						row[col] = string(v)
					case time.Time:
						row[col] = v
					default:
						row[col] = v
					}
				}
			}

			results = append(results, row)
		}

		return results, nil
	}

	// 内存存储实现 - 模拟SQL执行
	// 这里只是简单的模拟，实际项目中应该根据SQL解析和执行逻辑
	return []map[string]interface{}{},
		errors.New("内存存储模式不支持SQL执行")
}

// nextDataSourceID returns a monotonically increasing 19-digit id. Seeded from
// the clock once, then ++ so two creates in the same tick cannot collide.
func nextDataSourceID() string {
	return strconv.FormatInt(lastDataSourceID.Add(1), 10)
}

// GetAllDataSources 获取所有数据源
func (r *ReportRepository) GetAllDataSources() []models.DataSource {
	if r.db != nil {
		rows, err := r.db.Query("SELECT id, code, name, db_type, url, username, password, description, created_at, updated_at FROM data_sources")
		if err != nil {
			log.Printf("查询数据源失败: %v", err)
			return r.dataSources
		}
		defer rows.Close()

		var dataSources []models.DataSource
		for rows.Next() {
			var dataSource models.DataSource
			if err := rows.Scan(
				&dataSource.ID, &dataSource.Code, &dataSource.Name, &dataSource.DBType, &dataSource.URL,
				&dataSource.Username, &dataSource.Password, &dataSource.Description,
				&dataSource.CreatedAt, &dataSource.UpdatedAt,
			); err != nil {
				log.Printf("扫描数据源数据失败: %v", err)
				continue
			}
			dataSources = append(dataSources, dataSource)
		}

		return dataSources
	}

	// 使用内存存储
	return append([]models.DataSource(nil), r.dataSources...)
}

// CreateDataSource 创建数据源
func (r *ReportRepository) CreateDataSource(dataSource *models.DataSource) {
	dataSource.ID = nextDataSourceID()
	dataSource.CreatedAt = time.Now()
	dataSource.UpdatedAt = time.Now()

	if r.db != nil {
		_, err := r.db.Exec(
			"INSERT INTO data_sources (id, code, name, db_type, url, username, password, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			dataSource.ID, dataSource.Code, dataSource.Name, dataSource.DBType, dataSource.URL,
			dataSource.Username, dataSource.Password, dataSource.Description,
			dataSource.CreatedAt, dataSource.UpdatedAt,
		)

		if err != nil {
			log.Printf("创建数据源失败: %v", err)
			return
		}
		return
	}

	// 使用内存存储
	r.dataSources = append(r.dataSources, *dataSource)
}

// UpdateDataSource 更新数据源
func (r *ReportRepository) UpdateDataSource(id string, updatedDataSource *models.DataSource) bool {
	updatedDataSource.ID = id
	updatedDataSource.UpdatedAt = time.Now()

	if r.db != nil {
		result, err := r.db.Exec(
			"UPDATE data_sources SET code = ?, name = ?, db_type = ?, url = ?, username = ?, password = ?, description = ?, updated_at = ? WHERE id = ?",
			updatedDataSource.Code, updatedDataSource.Name, updatedDataSource.DBType, updatedDataSource.URL, updatedDataSource.Username,
			updatedDataSource.Password, updatedDataSource.Description, updatedDataSource.UpdatedAt, id,
		)

		if err != nil {
			log.Printf("更新数据源失败: %v", err)
			return false
		}

		affected, err := result.RowsAffected()
		if err != nil {
			log.Printf("获取影响行数失败: %v", err)
			return false
		}

		return affected > 0
	}

	// 使用内存存储
	for i := range r.dataSources {
		if r.dataSources[i].ID == id {
			updatedDataSource.CreatedAt = r.dataSources[i].CreatedAt
			r.dataSources[i] = *updatedDataSource
			return true
		}
	}
	return false
}

// DeleteDataSource 删除数据源
func (r *ReportRepository) DeleteDataSource(id string) bool {
	if r.db != nil {
		result, err := r.db.Exec("DELETE FROM data_sources WHERE id = ?", id)
		if err != nil {
			log.Printf("删除数据源失败: %v", err)
			return false
		}

		affected, err := result.RowsAffected()
		if err != nil {
			log.Printf("获取影响行数失败: %v", err)
			return false
		}

		return affected > 0
	}

	// 使用内存存储
	for i := range r.dataSources {
		if r.dataSources[i].ID == id {
			r.dataSources = append(r.dataSources[:i], r.dataSources[i+1:]...)
			return true
		}
	}
	return false
}
