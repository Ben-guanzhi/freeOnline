package main

import (
	"fmt"
	"log"

	"report-config/config"
	"report-config/controllers"
	"report-config/repository"
	"report-config/routes"
	"report-config/services"

	_ "report-config/docs"
)

func main() {
	// 加载配置
	cfg := config.GetConfig()

	// 保存原始端口配置
	originalPort := cfg.Port

	// 初始化数据库服务
	dbService, err := services.NewDBService(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Printf("数据库连接失败: %v，使用内存存储", err)
	}

	// 初始化依赖
	repo := repository.NewReportRepository()
	
	// 初始化配置服务（如果数据库连接成功）
	repo.InitConfigService(cfg)
	
	// 强制使用原始端口，避免端口冲突
	cfg.Port = originalPort

	// 初始化认证服务
	var authService *services.AuthService
	if dbService != nil {
		authService = services.NewAuthService(dbService)
		err = authService.InitAuthTables()
		if err != nil {
			log.Printf("初始化认证表结构失败: %v", err)
		}
	}

	// 初始化表单服务
	var formService *services.FormService
	if dbService != nil {
		formService = services.NewFormService(dbService)
		err = formService.InitFormTables()
		if err != nil {
			log.Printf("初始化表单表结构失败: %v", err)
		}
	}

	// 初始化代码生成服务
	var codeGenService *services.CodeGenService
	if formService != nil {
		codeGenService = services.NewCodeGenService(formService)
	}

	reportController := controllers.NewReportController(repo)

	// 设置路由
	router := routes.SetupRouter(reportController, authService, formService, codeGenService)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("服务器启动在 http://localhost%s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
