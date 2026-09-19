package utils

import (
	"fmt"
	"regexp"
	"strings"
)

// SQLParser SQL解析器
type SQLParser struct {}

// NewSQLParser 创建SQL解析器实例
func NewSQLParser() *SQLParser {
	return &SQLParser{}
}

// ParseSQLFields 解析SQL字段
func (p *SQLParser) ParseSQLFields(sql string) []map[string]string {
	sql = strings.TrimSpace(sql)
	fields := []map[string]string{}

	// 提取SELECT部分
	if strings.Contains(strings.ToUpper(sql), "SELECT") {
		// 简单处理，实际项目中可以使用更复杂的SQL解析库
		selectRegex := regexp.MustCompile(`SELECT\s+(.*?)\s+FROM`)
		matches := selectRegex.FindStringSubmatch(strings.ToUpper(sql))
		if len(matches) > 1 {
			selectPart := matches[1]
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
	}

	return fields
}

// ParseSQLParams 解析SQL参数
func (p *SQLParser) ParseSQLParams(sql string) []map[string]string {
	sql = strings.TrimSpace(sql)
	params := []map[string]string{}

	// 解析MyBatis风格的参数 #{param}
	paramRegex := regexp.MustCompile(`#\{(\w+)\}`)
	matches := paramRegex.FindAllStringSubmatch(sql, -1)
	for _, match := range matches {
		if len(match) > 1 {
			paramName := match[1]
			// 检查参数是否已经存在
			exists := false
			for _, p := range params {
				if p["paramName"] == paramName {
					exists = true
					break
				}
			}
			if !exists {
				params = append(params, map[string]string{
					"paramName":    paramName,
					"paramType":    "string",
					"defaultValue": "",
				})
			}
		}
	}

	// 解析${param}风格的参数
	paramRegex2 := regexp.MustCompile(`\$\{(\w+)\}`)
	matches2 := paramRegex2.FindAllStringSubmatch(sql, -1)
	for _, match := range matches2 {
		if len(match) > 1 {
			paramName := match[1]
			// 检查参数是否已经存在
			exists := false
			for _, p := range params {
				if p["paramName"] == paramName {
					exists = true
					break
				}
			}
			if !exists {
				params = append(params, map[string]string{
					"paramName":    paramName,
					"paramType":    "string",
					"defaultValue": "",
				})
			}
		}
	}

	return params
}

// ProcessSQLWithParams 处理SQL参数绑定
func (p *SQLParser) ProcessSQLWithParams(sql string, params map[string]interface{}) string {
	result := sql

	// 处理#{param}风格的参数
	paramRegex := regexp.MustCompile(`#\{(\w+)\}`)
	matches := paramRegex.FindAllStringSubmatch(sql, -1)
	for _, match := range matches {
		if len(match) > 1 {
			paramName := match[1]
			if value, ok := params[paramName]; ok {
				// 根据参数类型进行处理
				switch v := value.(type) {
				case string:
					result = strings.Replace(result, fmt.Sprintf("#{%s}", paramName), fmt.Sprintf("'%s'", v), 1)
				case int, int64, float64:
					result = strings.Replace(result, fmt.Sprintf("#{%s}", paramName), fmt.Sprintf("%v", v), 1)
				default:
					result = strings.Replace(result, fmt.Sprintf("#{%s}", paramName), fmt.Sprintf("'%v'", v), 1)
				}
			}
		}
	}

	// 处理${param}风格的参数
	paramRegex2 := regexp.MustCompile(`\$\{(\w+)\}`)
	matches2 := paramRegex2.FindAllStringSubmatch(sql, -1)
	for _, match := range matches2 {
		if len(match) > 1 {
			paramName := match[1]
			if value, ok := params[paramName]; ok {
				result = strings.Replace(result, fmt.Sprintf("${%s}", paramName), fmt.Sprintf("%v", value), 1)
			}
		}
	}

	return result
}

// IsValidSQL 验证SQL是否有效
func (p *SQLParser) IsValidSQL(sql string) bool {
	sql = strings.TrimSpace(sql)
	if sql == "" {
		return false
	}

	// 简单验证，实际项目中可以使用更复杂的验证逻辑
	upperSQL := strings.ToUpper(sql)
	return strings.Contains(upperSQL, "SELECT") ||
		strings.Contains(upperSQL, "INSERT") ||
		strings.Contains(upperSQL, "UPDATE") ||
		strings.Contains(upperSQL, "DELETE")
}
