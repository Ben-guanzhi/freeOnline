package controllers

import (
	"log"
	"net/http"
	"report-config/models"
	"report-config/repository"
	"report-config/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ReportController 报表控制器
// @Summary 报表管理API
// @Description 提供报表的增删改查、SQL解析、测试等功能
// @Tags 报表管理
// @Router /api/report [get]
type ReportController struct {
	repo *repository.ReportRepository
}

// NewReportController 创建报表控制器实例
func NewReportController(repo *repository.ReportRepository) *ReportController {
	return &ReportController{
		repo: repo,
	}
}

// GetReports 获取所有报表
// @Summary 获取报表列表
// @Description 获取所有报表的列表
// @Tags 报表管理
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "成功获取报表列表"
// @Router /api/report/list [get]
func (c *ReportController) GetReports(ctx *gin.Context) {
	// 尝试从缓存获取
	cacheKey := "reports:list"
	if cachedData, found := utils.GetCache().Get(cacheKey); found {
		ctx.JSON(http.StatusOK, cachedData)
		return
	}

	reports := c.repo.GetAll()
	// 转换为前端期望的格式
	var result []map[string]interface{}
	for _, report := range reports {
		result = append(result, map[string]interface{}{
			"id":          report.ID,
			"reportName":  report.Name,
			"reportCode":  report.Code,
			"dsName":      report.DataSource,
			"createTime":  report.CreatedAt,
		})
	}

	response := gin.H{
		"rows":  result,
		"total": len(result),
	}

	// 缓存结果，有效期5分钟
	utils.GetCache().Set(cacheKey, response, 5*time.Minute)

	ctx.JSON(http.StatusOK, response)
}

// GetReport 根据ID获取报表
func (c *ReportController) GetReport(ctx *gin.Context) {
	id := ctx.Param("id")
	report, found := c.repo.GetByID(id)
	if !found {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "报表不存在"})
		return
	}
	ctx.JSON(http.StatusOK, report)
}

// CreateReport 创建报表
// @Summary 创建报表
// @Description 创建一个新的报表
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param report body models.Report true "报表信息"
// @Success 201 {object} models.Report "成功创建报表"
// @Router /api/report [post]
func (c *ReportController) CreateReport(ctx *gin.Context) {
	var report models.Report
	if err := ctx.ShouldBindJSON(&report); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	c.repo.Create(&report)

	// 清除报表列表缓存
	utils.GetCache().Delete("reports:list")

	ctx.JSON(http.StatusCreated, report)
}

// UpdateReport 更新报表
// @Summary 更新报表
// @Description 更新一个现有的报表
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param id path string true "报表ID"
// @Param report body models.Report true "报表信息"
// @Success 200 {object} models.Report "成功更新报表"
// @Router /api/report [put]
func (c *ReportController) UpdateReport(ctx *gin.Context) {
	id := ctx.Param("id")
	var updatedReport models.Report
	if err := ctx.ShouldBindJSON(&updatedReport); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if !c.repo.Update(id, &updatedReport) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "报表不存在或更新失败"})
		return
	}

	// 清除报表列表缓存
	utils.GetCache().Delete("reports:list")

	ctx.JSON(http.StatusOK, updatedReport)
}

// DeleteReport 删除报表
// @Summary 删除报表
// @Description 删除一个现有的报表
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param id path string true "报表ID"
// @Success 200 {object} map[string]string "成功删除报表"
// @Router /api/report/{id} [delete]
func (c *ReportController) DeleteReport(ctx *gin.Context) {
	id := ctx.Param("id")
	if !c.repo.Delete(id) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "报表不存在或删除失败"})
		return
	}

	// 清除报表列表缓存
	utils.GetCache().Delete("reports:list")

	ctx.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// ParseSql 解析SQL生成字段和参数
// @Summary 解析SQL
// @Description 解析SQL语句，提取字段和参数
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param request body map[string]string true "SQL语句"
// @Success 200 {object} map[string]interface{} "成功解析SQL"
// @Router /api/report/parseSql [post]
func (c *ReportController) ParseSql(ctx *gin.Context) {
	var req struct {
		SQL string `json:"sql"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用新的SQL解析器
	parser := utils.NewSQLParser()
	fields := parser.ParseSQLFields(req.SQL)
	params := parser.ParseSQLParams(req.SQL)
	
	ctx.JSON(http.StatusOK, gin.H{
		"fields": fields,
		"params": params,
	})
}

// TestSql 测试SQL运行
// @Summary 测试SQL
// @Description 测试SQL语句的执行
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param request body map[string]interface{} true "SQL测试请求"
// @Success 200 {object} map[string]interface{} "成功测试SQL"
// @Router /api/report/testSql [post]
func (c *ReportController) TestSql(ctx *gin.Context) {
	var req struct {
		SQL        string            `json:"sql"`
		DataSource string            `json:"dataSource"`
		Params     map[string]string `json:"params"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用新的SQL解析器处理参数绑定
	parser := utils.NewSQLParser()
	
	// 转换参数类型
	params := make(map[string]interface{})
	for k, v := range req.Params {
		params[k] = v
	}
	
	// 处理SQL参数
	processedSQL := parser.ProcessSQLWithParams(req.SQL, params)
	log.Printf("处理后的SQL: %s", processedSQL)

	// 这里可以根据dataSource连接不同的数据库执行SQL
	// 为了演示，返回模拟数据
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    []map[string]interface{}{{
			"id":   1,
			"name": "测试数据",
		}},
	})
}

// PreviewReport 预览报表数据
// @Summary 预览报表
// @Description 预览报表的数据
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param code path string true "报表编码"
// @Success 200 {object} map[string]interface{} "成功预览报表"
// @Router /api/report/preview/{code} [get]
func (c *ReportController) PreviewReport(ctx *gin.Context) {
	code := ctx.Param("code")
	log.Printf("预览报表: %s", code)

	// 根据报表编码查询报表配置
	report, found := c.repo.GetByCode(code)
	if !found {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "报表不存在"})
		return
	}

	// 解析请求参数
	params := make(map[string]interface{})
	if err := ctx.ShouldBindQuery(&params); err != nil {
		log.Printf("解析请求参数失败: %v", err)
	}

	// 使用新的SQL解析器处理参数绑定
	parser := utils.NewSQLParser()
	processedSQL := parser.ProcessSQLWithParams(report.SQL, params)
	log.Printf("执行SQL: %s", processedSQL)

	// 执行SQL查询
	data, err := c.repo.ExecuteSQL(processedSQL)
	if err != nil {
		log.Printf("执行SQL失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "执行SQL失败: " + err.Error()})
		return
	}

	// 返回查询结果
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": data,
	})
}

// AIGenerateSql AI生成SQL
// @Summary AI生成SQL
// @Description 使用AI生成SQL语句
// @Tags 报表管理
// @Accept json
// @Produce json
// @Param request body map[string]string true "AI生成SQL请求"
// @Success 200 {object} map[string]string "成功生成SQL"
// @Router /api/report/ai/generate [post]
func (c *ReportController) AIGenerateSql(ctx *gin.Context) {
	var req struct {
		Content string `json:"content"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 这里可以集成AI模型生成SQL
	// 为了演示，返回模拟SQL
	ctx.JSON(http.StatusOK, gin.H{
		"sql": "SELECT * FROM table WHERE condition = 'value'",
	})
}

// GetConfigs 获取配置列表
func (c *ReportController) GetConfigs(ctx *gin.Context) {
	// 这里应该从配置服务中获取配置列表
	// 为了演示，返回模拟配置
	configs := []map[string]interface{}{
		{"key": "port", "value": "8081", "description": "服务器端口"},
		{"key": "cors_origins", "value": "http://localhost:3000,http://localhost:3003", "description": "CORS允许的来源"},
		{"key": "db_host", "value": "localhost", "description": "数据库主机"},
		{"key": "db_port", "value": "3306", "description": "数据库端口"},
		{"key": "db_user", "value": "admin", "description": "数据库用户名"},
		{"key": "db_name", "value": "report_config", "description": "数据库名称"},
	}
	ctx.JSON(http.StatusOK, configs)
}

// UpdateConfig 更新配置
func (c *ReportController) UpdateConfig(ctx *gin.Context) {
	var req struct {
		Key         string `json:"key"`
		Value       string `json:"value"`
		Description string `json:"description"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	// 这里应该调用配置服务更新配置
	// 为了演示，直接返回成功
	ctx.JSON(http.StatusOK, gin.H{"message": "配置更新成功"})
}

// GetDataSources 获取所有数据源
// @Summary 获取数据源列表
// @Description 获取所有数据源的列表
// @Tags 数据源管理
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "成功获取数据源列表"
// @Router /api/dataSource/list [get]
func (c *ReportController) GetDataSources(ctx *gin.Context) {
	// 尝试从缓存获取
	cacheKey := "datasources:list"
	if cachedData, found := utils.GetCache().Get(cacheKey); found {
		ctx.JSON(http.StatusOK, cachedData)
		return
	}

	dataSources := c.repo.GetAllDataSources()
	// 转换为前端期望的格式
	var result []map[string]interface{}
	for _, dataSource := range dataSources {
		result = append(result, map[string]interface{}{
			"id":          dataSource.ID,
			"code":        dataSource.Code,
			"name":        dataSource.Name,
			"dbType":      dataSource.DBType,
			"url":         dataSource.URL,
			"username":    dataSource.Username,
			"password":    dataSource.Password,
			"description": dataSource.Description,
			"createTime":  dataSource.CreatedAt,
		})
	}

	response := gin.H{
		"rows":  result,
		"total": len(result),
	}

	// 缓存结果，有效期10分钟
	utils.GetCache().Set(cacheKey, response, 10*time.Minute)

	ctx.JSON(http.StatusOK, response)
}

// CreateDataSource 创建数据源
// @Summary 创建数据源
// @Description 创建一个新的数据源
// @Tags 数据源管理
// @Accept json
// @Produce json
// @Param dataSource body models.DataSource true "数据源信息"
// @Success 201 {object} models.DataSource "成功创建数据源"
// @Router /api/dataSource [post]
func (c *ReportController) CreateDataSource(ctx *gin.Context) {
	var dataSource models.DataSource
	if err := ctx.ShouldBindJSON(&dataSource); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	c.repo.CreateDataSource(&dataSource)

	// 清除数据源列表缓存
	utils.GetCache().Delete("datasources:list")

	ctx.JSON(http.StatusCreated, dataSource)
}

// UpdateDataSource 更新数据源
// @Summary 更新数据源
// @Description 更新一个现有的数据源
// @Tags 数据源管理
// @Accept json
// @Produce json
// @Param dataSource body models.DataSource true "数据源信息"
// @Success 200 {object} models.DataSource "成功更新数据源"
// @Router /api/dataSource [put]
func (c *ReportController) UpdateDataSource(ctx *gin.Context) {
	var updatedDataSource models.DataSource
	if err := ctx.ShouldBindJSON(&updatedDataSource); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if !c.repo.UpdateDataSource(updatedDataSource.ID, &updatedDataSource) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "数据源不存在或更新失败"})
		return
	}

	// 清除数据源列表缓存
	utils.GetCache().Delete("datasources:list")

	ctx.JSON(http.StatusOK, updatedDataSource)
}

// DeleteDataSource 删除数据源
// @Summary 删除数据源
// @Description 删除一个现有的数据源
// @Tags 数据源管理
// @Accept json
// @Produce json
// @Param id path string true "数据源ID"
// @Success 200 {object} map[string]string "成功删除数据源"
// @Router /api/dataSource/{id} [delete]
func (c *ReportController) DeleteDataSource(ctx *gin.Context) {
	id := ctx.Param("id")
	if !c.repo.DeleteDataSource(id) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "数据源不存在或删除失败"})
		return
	}

	// 清除数据源列表缓存
	utils.GetCache().Delete("datasources:list")

	ctx.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// parseSQLFields 简单解析SQL字段
func parseSQLFields(sql string) []map[string]string {
	// 简单实现，实际项目中可以使用更复杂的SQL解析库
	sql = strings.ToUpper(sql)
	fields := []map[string]string{}

	// 提取SELECT部分的字段
	if strings.Contains(sql, "SELECT") {
		selectPart := sql[strings.Index(sql, "SELECT")+6:]
		if strings.Contains(selectPart, "FROM") {
			selectPart = selectPart[:strings.Index(selectPart, "FROM")]
		}

		fieldList := strings.Split(selectPart, ",")
		for _, field := range fieldList {
			field = strings.TrimSpace(field)
			if field != "" {
				// 提取字段名
				fieldName := field
				if strings.Contains(field, " ") {
					parts := strings.Fields(field)
					fieldName = parts[len(parts)-1]
				}
				if strings.Contains(fieldName, ".") {
					parts := strings.Split(fieldName, ".")
					fieldName = parts[len(parts)-1]
				}

				fields = append(fields, map[string]string{
					"fieldName":   fieldName,
					"displayName": fieldName,
				})
			}
		}
	}

	return fields
}