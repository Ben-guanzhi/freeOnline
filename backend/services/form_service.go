package services

import (
	"time"

	"report-config/models"
)

// FormService 表单服务
type FormService struct {
	db *DBService
}

// NewFormService 创建表单服务实例
func NewFormService(db *DBService) *FormService {
	return &FormService{db: db}
}

// InitFormTables 初始化表单相关表结构
func (s *FormService) InitFormTables() error {
	// 创建表单表
	formTableSQL := `
	CREATE TABLE IF NOT EXISTS forms (
		id VARCHAR(36) PRIMARY KEY,
		form_name VARCHAR(100) UNIQUE NOT NULL,
		form_code VARCHAR(50) UNIQUE NOT NULL,
		description VARCHAR(200),
		status VARCHAR(20) DEFAULT 'active',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	);
	`

	// 创建表单字段表
	formFieldTableSQL := `
	CREATE TABLE IF NOT EXISTS form_fields (
		id VARCHAR(36) PRIMARY KEY,
		form_id VARCHAR(36) NOT NULL,
		field_name VARCHAR(50) NOT NULL,
		field_label VARCHAR(100) NOT NULL,
		field_type VARCHAR(50) NOT NULL,
		field_value VARCHAR(200),
		placeholder VARCHAR(200),
		required BOOLEAN DEFAULT false,
		readonly BOOLEAN DEFAULT false,
		disabled BOOLEAN DEFAULT false,
		sort INT DEFAULT 0,
		options TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		FOREIGN KEY (form_id) REFERENCES forms(id)
	);
	`

	// 创建表单数据表
	formDataTableSQL := `
	CREATE TABLE IF NOT EXISTS form_data (
		id VARCHAR(36) PRIMARY KEY,
		form_id VARCHAR(36) NOT NULL,
		form_code VARCHAR(50) NOT NULL,
		data TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		FOREIGN KEY (form_id) REFERENCES forms(id)
	);
	`

	// 执行SQL语句
	queries := []string{formTableSQL, formFieldTableSQL, formDataTableSQL}
	for _, query := range queries {
		_, err := s.db.Exec(query)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateForm 创建表单
func (s *FormService) CreateForm(form *models.Form) error {
	_, err := s.db.Exec(
		"INSERT INTO forms (id, form_name, form_code, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		form.ID, form.FormName, form.FormCode, form.Description, form.Status, time.Now(), time.Now(),
	)
	return err
}

// UpdateForm 更新表单
func (s *FormService) UpdateForm(id string, form *models.Form) error {
	_, err := s.db.Exec(
		"UPDATE forms SET form_name = ?, form_code = ?, description = ?, status = ?, updated_at = ? WHERE id = ?",
		form.FormName, form.FormCode, form.Description, form.Status, time.Now(), id,
	)
	return err
}

// DeleteForm 删除表单
func (s *FormService) DeleteForm(id string) error {
	// 先删除关联的字段和数据
	_, err := s.db.Exec("DELETE FROM form_fields WHERE form_id = ?", id)
	if err != nil {
		return err
	}

	_, err = s.db.Exec("DELETE FROM form_data WHERE form_id = ?", id)
	if err != nil {
		return err
	}

	// 再删除表单
	_, err = s.db.Exec("DELETE FROM forms WHERE id = ?", id)
	return err
}

// GetFormByID 根据ID获取表单
func (s *FormService) GetFormByID(id string) (*models.Form, error) {
	var form models.Form
	err := s.db.QueryRow(
		"SELECT id, form_name, form_code, description, status, created_at, updated_at FROM forms WHERE id = ?",
		id,
	).Scan(&form.ID, &form.FormName, &form.FormCode, &form.Description, &form.Status, &form.CreatedAt, &form.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &form, nil
}

// GetFormByCode 根据编码获取表单
func (s *FormService) GetFormByCode(code string) (*models.Form, error) {
	var form models.Form
	err := s.db.QueryRow(
		"SELECT id, form_name, form_code, description, status, created_at, updated_at FROM forms WHERE form_code = ?",
		code,
	).Scan(&form.ID, &form.FormName, &form.FormCode, &form.Description, &form.Status, &form.CreatedAt, &form.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &form, nil
}

// GetAllForms 获取所有表单
func (s *FormService) GetAllForms() ([]models.Form, error) {
	rows, err := s.db.Query(
		"SELECT id, form_name, form_code, description, status, created_at, updated_at FROM forms",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var forms []models.Form
	for rows.Next() {
		var form models.Form
		err := rows.Scan(&form.ID, &form.FormName, &form.FormCode, &form.Description, &form.Status, &form.CreatedAt, &form.UpdatedAt)
		if err != nil {
			return nil, err
		}
		forms = append(forms, form)
	}

	return forms, nil
}

// CreateFormField 创建表单字段
func (s *FormService) CreateFormField(field *models.FormField) error {
	_, err := s.db.Exec(
		"INSERT INTO form_fields (id, form_id, field_name, field_label, field_type, field_value, placeholder, required, readonly, disabled, sort, options, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		field.ID, field.FormID, field.FieldName, field.FieldLabel, field.FieldType, field.FieldValue, field.Placeholder, field.Required, field.Readonly, field.Disabled, field.Sort, field.Options, time.Now(), time.Now(),
	)
	return err
}

// UpdateFormField 更新表单字段
func (s *FormService) UpdateFormField(id string, field *models.FormField) error {
	_, err := s.db.Exec(
		"UPDATE form_fields SET field_name = ?, field_label = ?, field_type = ?, field_value = ?, placeholder = ?, required = ?, readonly = ?, disabled = ?, sort = ?, options = ?, updated_at = ? WHERE id = ?",
		field.FieldName, field.FieldLabel, field.FieldType, field.FieldValue, field.Placeholder, field.Required, field.Readonly, field.Disabled, field.Sort, field.Options, time.Now(), id,
	)
	return err
}

// DeleteFormField 删除表单字段
func (s *FormService) DeleteFormField(id string) error {
	_, err := s.db.Exec("DELETE FROM form_fields WHERE id = ?", id)
	return err
}

// GetFormFieldsByFormID 根据表单ID获取所有字段
func (s *FormService) GetFormFieldsByFormID(formID string) ([]models.FormField, error) {
	rows, err := s.db.Query(
		"SELECT id, form_id, field_name, field_label, field_type, field_value, placeholder, required, readonly, disabled, sort, options, created_at, updated_at FROM form_fields WHERE form_id = ? ORDER BY sort ASC",
		formID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fields []models.FormField
	for rows.Next() {
		var field models.FormField
		err := rows.Scan(&field.ID, &field.FormID, &field.FieldName, &field.FieldLabel, &field.FieldType, &field.FieldValue, &field.Placeholder, &field.Required, &field.Readonly, &field.Disabled, &field.Sort, &field.Options, &field.CreatedAt, &field.UpdatedAt)
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}

	return fields, nil
}

// CreateFormData 创建表单数据
func (s *FormService) CreateFormData(data *models.FormData) error {
	_, err := s.db.Exec(
		"INSERT INTO form_data (id, form_id, form_code, data, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		data.ID, data.FormID, data.FormCode, data.Data, time.Now(), time.Now(),
	)
	return err
}

// UpdateFormData 更新表单数据
func (s *FormService) UpdateFormData(id string, data *models.FormData) error {
	_, err := s.db.Exec(
		"UPDATE form_data SET data = ?, updated_at = ? WHERE id = ?",
		data.Data, time.Now(), id,
	)
	return err
}

// DeleteFormData 删除表单数据
func (s *FormService) DeleteFormData(id string) error {
	_, err := s.db.Exec("DELETE FROM form_data WHERE id = ?", id)
	return err
}

// GetFormDataByID 根据ID获取表单数据
func (s *FormService) GetFormDataByID(id string) (*models.FormData, error) {
	var data models.FormData
	err := s.db.QueryRow(
		"SELECT id, form_id, form_code, data, created_at, updated_at FROM form_data WHERE id = ?",
		id,
	).Scan(&data.ID, &data.FormID, &data.FormCode, &data.Data, &data.CreatedAt, &data.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &data, nil
}

// GetFormDataByFormID 根据表单ID获取所有数据
func (s *FormService) GetFormDataByFormID(formID string) ([]models.FormData, error) {
	rows, err := s.db.Query(
		"SELECT id, form_id, form_code, data, created_at, updated_at FROM form_data WHERE form_id = ?",
		formID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dataList []models.FormData
	for rows.Next() {
		var data models.FormData
		err := rows.Scan(&data.ID, &data.FormID, &data.FormCode, &data.Data, &data.CreatedAt, &data.UpdatedAt)
		if err != nil {
			return nil, err
		}
		dataList = append(dataList, data)
	}

	return dataList, nil
}
