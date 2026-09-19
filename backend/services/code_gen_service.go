package services

import (
	"fmt"
	"strings"

	"report-config/models"
)

// CodeGenService 代码生成服务
type CodeGenService struct {
	formService *FormService
}

// NewCodeGenService 创建代码生成服务实例
func NewCodeGenService(formService *FormService) *CodeGenService {
	return &CodeGenService{
		formService: formService,
	}
}

// GenerateCode 生成代码
func (s *CodeGenService) GenerateCode(formId string, templateType string) (map[string]string, error) {
	// 获取表单信息
	form, err := s.formService.GetFormByID(formId)
	if err != nil {
		return nil, err
	}

	// 获取表单字段
	fields, err := s.formService.GetFormFieldsByFormID(formId)
	if err != nil {
		return nil, err
	}

	// 生成代码
	code := make(map[string]string)

	switch templateType {
	case "frontend":
		code["vue"] = s.generateFrontendCode(form, fields)
	case "backend":
		code["go"] = s.generateBackendCode(form, fields)
	case "full":
		code["vue"] = s.generateFrontendCode(form, fields)
		code["go"] = s.generateBackendCode(form, fields)
	default:
		return nil, fmt.Errorf("不支持的模板类型: %s", templateType)
	}

	return code, nil
}

// generateFrontendCode 生成前端代码
func (s *CodeGenService) generateFrontendCode(form *models.Form, fields []models.FormField) string {
	// 生成Vue组件代码
	var sb strings.Builder

	sb.WriteString("<template>\n")
	sb.WriteString("  <div class=\"" + form.FormCode + "-form\">\n")
	sb.WriteString("    <el-card>\n")
	sb.WriteString("      <template #header>\n")
	sb.WriteString("        <div class=\"card-header\">\n")
	sb.WriteString("          <span>" + form.FormName + "</span>\n")
	sb.WriteString("        </div>\n")
	sb.WriteString("      </template>\n")
	sb.WriteString("      <el-form :model=\"formData\" label-width=\"100px\">\n")

	// 生成表单字段
	for _, field := range fields {
		sb.WriteString("        <el-form-item :label=\"'" + field.FieldLabel + "'\" :required=\"" + fmt.Sprintf("%t", field.Required) + "\">\n")

		switch field.FieldType {
		case "input":
			sb.WriteString("          <el-input v-model=\"formData." + field.FieldName + "\" placeholder=\"请输入" + field.FieldLabel + "\" />")
		case "textarea":
			sb.WriteString("          <el-input v-model=\"formData." + field.FieldName + "\" type=\"textarea\" :rows=\"3\" placeholder=\"请输入" + field.FieldLabel + "\" />")
		case "number":
			sb.WriteString("          <el-input-number v-model=\"formData." + field.FieldName + "\" />")
		case "date":
			sb.WriteString("          <el-date-picker v-model=\"formData." + field.FieldName + "\" type=\"date\" placeholder=\"选择日期\" />")
		case "datetime":
			sb.WriteString("          <el-date-picker v-model=\"formData." + field.FieldName + "\" type=\"datetime\" placeholder=\"选择日期时间\" />")
		case "select":
			sb.WriteString("          <el-select v-model=\"formData." + field.FieldName + "\" placeholder=\"请选择" + field.FieldLabel + "\">\n")
			sb.WriteString("            <el-option v-for=\"option in " + field.FieldName + "Options\" :key=\"option.value\" :label=\"option.label\" :value=\"option.value\" />")
			sb.WriteString("          </el-select>")
		case "radio":
			sb.WriteString("          <el-radio-group v-model=\"formData." + field.FieldName + "\">\n")
			sb.WriteString("            <el-radio v-for=\"option in " + field.FieldName + "Options\" :key=\"option.value\" :label=\"option.value\">{{ option.label }}</el-radio>")
			sb.WriteString("          </el-radio-group>")
		case "checkbox":
			sb.WriteString("          <el-checkbox-group v-model=\"formData." + field.FieldName + "\">\n")
			sb.WriteString("            <el-checkbox v-for=\"option in " + field.FieldName + "Options\" :key=\"option.value\" :label=\"option.value\">{{ option.label }}</el-checkbox>")
			sb.WriteString("          </el-checkbox-group>")
		case "file":
			sb.WriteString("          <el-upload action=\"/api/upload\" :on-success=\"handleUploadSuccess\" :file-list=\"" + field.FieldName + "FileList\">\n")
			sb.WriteString("            <el-button type=\"primary\"><el-icon><Upload /></el-icon> 上传文件</el-button>")
			sb.WriteString("          </el-upload>")
		case "image":
			sb.WriteString("          <el-upload action=\"/api/upload\" :on-success=\"handleUploadSuccess\" :file-list=\"" + field.FieldName + "FileList\" :list-type=\"picture\">\n")
			sb.WriteString("            <el-button type=\"primary\"><el-icon><Upload /></el-icon> 上传图片</el-button>")
			sb.WriteString("          </el-upload>")
		}

		sb.WriteString("\n        </el-form-item>\n")
	}

	sb.WriteString("        <el-form-item>\n")
	sb.WriteString("          <el-button type=\"primary\" @click=\"handleSubmit\">提交</el-button>\n")
	sb.WriteString("          <el-button @click=\"resetForm\">重置</el-button>\n")
	sb.WriteString("        </el-form-item>\n")
	sb.WriteString("      </el-form>\n")
	sb.WriteString("    </el-card>\n")
	sb.WriteString("  </div>\n")
	sb.WriteString("</template>\n\n")

	sb.WriteString("<script setup>\n")
	sb.WriteString("import { ref, reactive } from 'vue'\n")
	sb.WriteString("import { ElMessage } from 'element-plus'\n")
	sb.WriteString("import { Upload } from '@element-plus/icons-vue'\n")

	// 生成表单数据
	sb.WriteString("const formData = reactive({")
	for i, field := range fields {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("\n  " + field.FieldName + ": '" + field.FieldValue + "'")
	}
	sb.WriteString("\n})\n\n")

	// 生成选项数据
	for _, field := range fields {
		if field.FieldType == "select" || field.FieldType == "radio" || field.FieldType == "checkbox" {
			sb.WriteString("const " + field.FieldName + "Options = ref([")
			if field.Options != "" {
				// 解析选项
				sb.WriteString("\n  { value: '1', label: '选项1' },")
				sb.WriteString("\n  { value: '2', label: '选项2' }")
			}
			sb.WriteString("\n])\n\n")
		}
	}

	// 生成文件列表
	for _, field := range fields {
		if field.FieldType == "file" || field.FieldType == "image" {
			sb.WriteString("const " + field.FieldName + "FileList = ref([])\n\n")
		}
	}

	// 生成方法
	sb.WriteString("const handleSubmit = async () => {\n")
	sb.WriteString("  try {\n")
	sb.WriteString("    // 提交表单数据\n")
	sb.WriteString("    ElMessage.success('提交成功')\n")
	sb.WriteString("  } catch (error) {\n")
	sb.WriteString("    console.error('提交失败:', error)\n")
	sb.WriteString("    ElMessage.error('提交失败')\n")
	sb.WriteString("  }\n")
	sb.WriteString("}\n\n")

	sb.WriteString("const resetForm = () => {\n")
	sb.WriteString("  // 重置表单\n")
	sb.WriteString("}\n\n")

	sb.WriteString("const handleUploadSuccess = (response, uploadFile) => {\n")
	sb.WriteString("  // 处理上传成功\n")
	sb.WriteString("}\n")
	sb.WriteString("</script>\n\n")

	sb.WriteString("<style lang=\"scss\" scoped>\n")
	sb.WriteString("." + form.FormCode + "-form {\n")
	sb.WriteString("  padding: 20px;\n")
	sb.WriteString("  .card-header {\n")
	sb.WriteString("    display: flex;\n")
	sb.WriteString("    justify-content: space-between;\n")
	sb.WriteString("    align-items: center;\n")
	sb.WriteString("  }\n")
	sb.WriteString("}\n")
	sb.WriteString("</style>")

	return sb.String()
}

// generateBackendCode 生成后端代码
func (s *CodeGenService) generateBackendCode(form *models.Form, fields []models.FormField) string {
	// 生成Go代码
	var sb strings.Builder

	sb.WriteString("package controllers\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"fmt\"\n")
	sb.WriteString("\t\"net/http\"\n")
	sb.WriteString("\t\"time\"\n")
	sb.WriteString("\t\"github.com/gin-gonic/gin\"\n")
	sb.WriteString("\t\"report-config/models\"\n")
	sb.WriteString("\t\"report-config/services\"\n")
	sb.WriteString(")\n\n")

	sb.WriteString("// " + strings.Title(form.FormCode) + "Controller 控制器\n")
	sb.WriteString("type " + strings.Title(form.FormCode) + "Controller struct {\n")
	sb.WriteString("\tformService *services.FormService\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// New" + strings.Title(form.FormCode) + "Controller 创建控制器实例\n")
	sb.WriteString("func New" + strings.Title(form.FormCode) + "Controller(formService *services.FormService) *" + strings.Title(form.FormCode) + "Controller {\n")
	sb.WriteString("\treturn &" + strings.Title(form.FormCode) + "Controller{\n")
	sb.WriteString("\t\tformService: formService,\n")
	sb.WriteString("\t}\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Get" + strings.Title(form.FormCode) + "List 获取列表\n")
	sb.WriteString("func (c *" + strings.Title(form.FormCode) + "Controller) Get" + strings.Title(form.FormCode) + "List(ctx *gin.Context) {\n")
	sb.WriteString("\tformId := \"" + form.ID + "\"\n")
	sb.WriteString("\tdataList, err := c.formService.GetFormDataByFormID(formId)\n")
	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tctx.JSON(http.StatusInternalServerError, gin.H{\"error\": \"获取数据失败\"})\n")
	sb.WriteString("\t\treturn\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tctx.JSON(http.StatusOK, gin.H{\n")
	sb.WriteString("\t\t\"rows\":  dataList,\n")
	sb.WriteString("\t\t\"total\": len(dataList),\n")
	sb.WriteString("\t})\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Create" + strings.Title(form.FormCode) + " 创建数据\n")
	sb.WriteString("func (c *" + strings.Title(form.FormCode) + "Controller) Create" + strings.Title(form.FormCode) + "(ctx *gin.Context) {\n")
	sb.WriteString("\tvar data models.FormData\n")
	sb.WriteString("\tif err := ctx.ShouldBindJSON(&data); err != nil {\n")
	sb.WriteString("\t\tctx.JSON(http.StatusBadRequest, gin.H{\"error\": \"参数错误\"})\n")
	sb.WriteString("\t\treturn\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tdata.FormID = \"" + form.ID + "\"\n")
	sb.WriteString("\tdata.ID = fmt.Sprintf(\"%d\", time.Now().UnixNano())\n")
	sb.WriteString("\tdata.CreatedAt = time.Now()\n")
	sb.WriteString("\tdata.UpdatedAt = time.Now()\n")
	sb.WriteString("\terr := c.formService.CreateFormData(&data)\n")
	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tctx.JSON(http.StatusInternalServerError, gin.H{\"error\": \"创建数据失败\"})\n")
	sb.WriteString("\t\treturn\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tctx.JSON(http.StatusCreated, data)\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Update" + strings.Title(form.FormCode) + " 更新数据\n")
	sb.WriteString("func (c *" + strings.Title(form.FormCode) + "Controller) Update" + strings.Title(form.FormCode) + "(ctx *gin.Context) {\n")
	sb.WriteString("\tid := ctx.Param(\"id\")\n")
	sb.WriteString("\tvar data models.FormData\n")
	sb.WriteString("\tif err := ctx.ShouldBindJSON(&data); err != nil {\n")
	sb.WriteString("\t\tctx.JSON(http.StatusBadRequest, gin.H{\"error\": \"参数错误\"})\n")
	sb.WriteString("\t\treturn\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tdata.UpdatedAt = time.Now()\n")
	sb.WriteString("\terr := c.formService.UpdateFormData(id, &data)\n")
	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tctx.JSON(http.StatusInternalServerError, gin.H{\"error\": \"更新数据失败\"})\n")
	sb.WriteString("\t\treturn\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tctx.JSON(http.StatusOK, data)\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Delete" + strings.Title(form.FormCode) + " 删除数据\n")
	sb.WriteString("func (c *" + strings.Title(form.FormCode) + "Controller) Delete" + strings.Title(form.FormCode) + "(ctx *gin.Context) {\n")
	sb.WriteString("\tid := ctx.Param(\"id\")\n")
	sb.WriteString("\terr := c.formService.DeleteFormData(id)\n")
	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tctx.JSON(http.StatusInternalServerError, gin.H{\"error\": \"删除数据失败\"})\n")
	sb.WriteString("\t\treturn\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tctx.JSON(http.StatusOK, gin.H{\"message\": \"删除成功\"})\n")
	sb.WriteString("}\n")

	return sb.String()
}
