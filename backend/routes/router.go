package routes

import (
	"time"

	"report-config/controllers"
	"report-config/models"
	"report-config/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter 设置路由
func SetupRouter(reportController *controllers.ReportController, authService *services.AuthService, formService *services.FormService, codeGenService *services.CodeGenService) *gin.Engine {
	// 创建Gin引擎
	r := gin.Default()

	// 配置CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001", "http://localhost:3003"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 3600,
	}))

	// API路由
	api := r.Group("/api")
	{
		// 认证路由
		auth := api.Group("/auth")
		{
			auth.POST("/login", func(c *gin.Context) {
				var req struct {
					Username string `json:"username"`
					Password string `json:"password"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if authService == nil {
					c.JSON(500, gin.H{"error": "认证服务未初始化"})
					return
				}
				user, err := authService.Login(req.Username, req.Password)
				if err != nil {
					c.JSON(401, gin.H{"error": err.Error()})
					return
				}
				c.JSON(200, gin.H{
					"token": user.ID,
					"user":  user,
				})
			})
			auth.POST("/register", func(c *gin.Context) {
				var req struct {
					Username string `json:"username"`
					Password string `json:"password"`
					Name     string `json:"name"`
					Email    string `json:"email"`
					Phone    string `json:"phone"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if authService == nil {
					c.JSON(500, gin.H{"error": "认证服务未初始化"})
					return
				}
				user, err := authService.Register(req.Username, req.Password, req.Name, req.Email, req.Phone)
				if err != nil {
					c.JSON(400, gin.H{"error": err.Error()})
					return
				}
				c.JSON(201, gin.H{
					"token": user.ID,
					"user":  user,
				})
			})
			auth.GET("/user", func(c *gin.Context) {
				userID := c.GetHeader("Authorization")
				if userID == "" {
					c.JSON(401, gin.H{"error": "未提供认证信息"})
					return
				}
				if authService == nil {
					c.JSON(500, gin.H{"error": "认证服务未初始化"})
					return
				}
				user, err := authService.GetUserByID(userID)
				if err != nil {
					c.JSON(404, gin.H{"error": "用户不存在"})
					return
				}
				c.JSON(200, user)
			})
		}

		// 报表路由 - 兼容前端API调用
		report := api.Group("/report")
		{
			report.GET("/list", reportController.GetReports)
			report.POST("", reportController.CreateReport)
			report.PUT("", reportController.UpdateReport)
			report.DELETE("/:id", reportController.DeleteReport)
			report.POST("/parseSql", reportController.ParseSql)
			report.POST("/testSql", reportController.TestSql)
			report.GET("/preview/:code", reportController.PreviewReport)
			report.POST("/ai/generate", reportController.AIGenerateSql)
		}

		// 保留原有路由结构，确保兼容性
		reports := api.Group("/reports")
		{
			reports.GET("", reportController.GetReports)
			reports.GET("/:id", reportController.GetReport)
			reports.POST("", reportController.CreateReport)
			reports.PUT("/:id", reportController.UpdateReport)
			reports.DELETE("/:id", reportController.DeleteReport)
		}

		// 配置管理路由
		config := api.Group("/config")
		{
			config.GET("", reportController.GetConfigs)
			config.PUT("", reportController.UpdateConfig)
		}

		// 数据源管理路由
		dataSource := api.Group("/dataSource")
		{
			dataSource.GET("/list", reportController.GetDataSources)
			dataSource.POST("", reportController.CreateDataSource)
			dataSource.PUT("", reportController.UpdateDataSource)
			dataSource.DELETE("/:id", reportController.DeleteDataSource)
		}

		// 用户管理路由
		user := api.Group("/user")
		{
			user.GET("/list", func(c *gin.Context) {
				if authService == nil {
					c.JSON(500, gin.H{"error": "认证服务未初始化"})
					return
				}
				users, err := authService.GetAllUsers()
				if err != nil {
					c.JSON(500, gin.H{"error": "获取用户列表失败"})
					return
				}
				c.JSON(200, gin.H{
					"rows":  users,
					"total": len(users),
				})
			})
		}

		// 表单管理路由
		form := api.Group("/form")
		{
			// 表单管理
			form.GET("/list", func(c *gin.Context) {
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				forms, err := formService.GetAllForms()
				if err != nil {
					c.JSON(500, gin.H{"error": "获取表单列表失败"})
					return
				}
				c.JSON(200, gin.H{
					"rows":  forms,
					"total": len(forms),
				})
			})
			form.GET("/:id", func(c *gin.Context) {
				id := c.Param("id")
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				form, err := formService.GetFormByID(id)
				if err != nil {
					c.JSON(404, gin.H{"error": "表单不存在"})
					return
				}
				c.JSON(200, form)
			})
			form.POST("", func(c *gin.Context) {
				var form models.Form
				if err := c.ShouldBindJSON(&form); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.CreateForm(&form)
				if err != nil {
					c.JSON(500, gin.H{"error": "创建表单失败"})
					return
				}
				c.JSON(201, form)
			})
			form.PUT("/:id", func(c *gin.Context) {
				id := c.Param("id")
				var form models.Form
				if err := c.ShouldBindJSON(&form); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.UpdateForm(id, &form)
				if err != nil {
					c.JSON(500, gin.H{"error": "更新表单失败"})
					return
				}
				c.JSON(200, form)
			})
			form.DELETE("/:id", func(c *gin.Context) {
				id := c.Param("id")
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.DeleteForm(id)
				if err != nil {
					c.JSON(500, gin.H{"error": "删除表单失败"})
					return
				}
				c.JSON(200, gin.H{"message": "删除成功"})
			})

			// 表单字段管理
			form.GET("/fields/:formId", func(c *gin.Context) {
				formId := c.Param("formId")
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				fields, err := formService.GetFormFieldsByFormID(formId)
				if err != nil {
					c.JSON(500, gin.H{"error": "获取表单字段失败"})
					return
				}
				c.JSON(200, fields)
			})
			form.POST("/field", func(c *gin.Context) {
				var field models.FormField
				if err := c.ShouldBindJSON(&field); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.CreateFormField(&field)
				if err != nil {
					c.JSON(500, gin.H{"error": "创建表单字段失败"})
					return
				}
				c.JSON(201, field)
			})
			form.PUT("/field/:id", func(c *gin.Context) {
				id := c.Param("id")
				var field models.FormField
				if err := c.ShouldBindJSON(&field); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.UpdateFormField(id, &field)
				if err != nil {
					c.JSON(500, gin.H{"error": "更新表单字段失败"})
					return
				}
				c.JSON(200, field)
			})
			form.DELETE("/field/:id", func(c *gin.Context) {
				id := c.Param("id")
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.DeleteFormField(id)
				if err != nil {
					c.JSON(500, gin.H{"error": "删除表单字段失败"})
					return
				}
				c.JSON(200, gin.H{"message": "删除成功"})
			})

			// 表单数据管理
			form.GET("/data/:formId", func(c *gin.Context) {
				formId := c.Param("formId")
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				dataList, err := formService.GetFormDataByFormID(formId)
				if err != nil {
					c.JSON(500, gin.H{"error": "获取表单数据失败"})
					return
				}
				c.JSON(200, gin.H{
					"rows":  dataList,
					"total": len(dataList),
				})
			})
			form.POST("/data", func(c *gin.Context) {
				var data models.FormData
				if err := c.ShouldBindJSON(&data); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.CreateFormData(&data)
				if err != nil {
					c.JSON(500, gin.H{"error": "创建表单数据失败"})
					return
				}
				c.JSON(201, data)
			})
			form.PUT("/data/:id", func(c *gin.Context) {
				id := c.Param("id")
				var data models.FormData
				if err := c.ShouldBindJSON(&data); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.UpdateFormData(id, &data)
				if err != nil {
					c.JSON(500, gin.H{"error": "更新表单数据失败"})
					return
				}
				c.JSON(200, data)
			})
			form.DELETE("/data/:id", func(c *gin.Context) {
				id := c.Param("id")
				if formService == nil {
					c.JSON(500, gin.H{"error": "表单服务未初始化"})
					return
				}
				err := formService.DeleteFormData(id)
				if err != nil {
					c.JSON(500, gin.H{"error": "删除表单数据失败"})
					return
				}
				c.JSON(200, gin.H{"message": "删除成功"})
			})

			// 代码生成
			form.POST("/code/generate", func(c *gin.Context) {
				var req struct {
					FormID       string `json:"formId"`
					TemplateType string `json:"templateType"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(400, gin.H{"error": "参数错误"})
					return
				}
				if codeGenService == nil {
					c.JSON(500, gin.H{"error": "代码生成服务未初始化"})
					return
				}
				code, err := codeGenService.GenerateCode(req.FormID, req.TemplateType)
				if err != nil {
					c.JSON(500, gin.H{"error": "生成代码失败"})
					return
				}
				c.JSON(200, code)
			})
		}
	}

	// 添加Swagger文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 健康检查路由
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
		})
	})

	return r
}
