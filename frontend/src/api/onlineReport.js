import request from '@/utils/request'

// 报表配置列表
export function listReport(query) {
  return request({
    url: '/report/list',
    method: 'get',
    params: query
  })
}

// 新增报表
export function addReport(data) {
  return request({
    url: '/report',
    method: 'post',
    data
  })
}

// 修改报表
export function updateReport(data) {
  return request({
    url: '/report',
    method: 'put',
    data
  })
}

// 删除报表
export function delReport(id) {
  return request({
    url: '/report/' + id,
    method: 'delete'
  })
}

// SQL解析生成字段
export function parseSql(sql) {
  return request({
    url: '/report/parseSql',
    method: 'post',
    data: { sql }
  })
}

// SQL测试运行
export function testSql(data) {
  return request({
    url: '/report/testSql',
    method: 'post',
    data
  })
}

// 预览报表数据
export function previewReport(reportCode) {
  return request({
    url: '/report/preview/' + reportCode,
    method: 'get'
  })
}

// AI生成SQL
export function aiGenerateSql(content) {
  return request({
    url: '/report/ai/generate',
    method: 'post',
    data: { content }
  })
}

// 数据源管理
// 获取数据源列表
export function listDataSource(query) {
  return request({
    url: '/dataSource/list',
    method: 'get',
    params: query
  })
}

// 新增数据源
export function addDataSource(data) {
  return request({
    url: '/dataSource',
    method: 'post',
    data
  })
}

// 修改数据源
export function updateDataSource(data) {
  return request({
    url: '/dataSource',
    method: 'put',
    data
  })
}

// 删除数据源
export function delDataSource(id) {
  return request({
    url: '/dataSource/' + id,
    method: 'delete'
  })
}

// 认证管理
// 用户登录
export function login(data) {
  return request({
    url: '/auth/login',
    method: 'post',
    data
  })
}

// 用户注册
export function register(data) {
  return request({
    url: '/auth/register',
    method: 'post',
    data
  })
}

// 获取当前用户信息
export function getCurrentUser() {
  return request({
    url: '/auth/user',
    method: 'get',
    headers: {
      'Authorization': localStorage.getItem('token')
    }
  })
}

// 用户管理
// 获取用户列表
export function listUser(query) {
  return request({
    url: '/user/list',
    method: 'get',
    params: query
  })
}

// 表单管理
// 获取表单列表
export function listForm(query) {
  return request({
    url: '/form/list',
    method: 'get',
    params: query
  })
}

// 获取表单详情
export function getForm(id) {
  return request({
    url: '/form/' + id,
    method: 'get'
  })
}

// 创建表单
export function addForm(data) {
  return request({
    url: '/form',
    method: 'post',
    data
  })
}

// 更新表单
export function updateForm(id, data) {
  return request({
    url: '/form/' + id,
    method: 'put',
    data
  })
}

// 删除表单
export function delForm(id) {
  return request({
    url: '/form/' + id,
    method: 'delete'
  })
}

// 获取表单字段
export function listFormFields(formId) {
  return request({
    url: '/form/fields/' + formId,
    method: 'get'
  })
}

// 创建表单字段
export function addFormField(data) {
  return request({
    url: '/form/field',
    method: 'post',
    data
  })
}

// 更新表单字段
export function updateFormField(id, data) {
  return request({
    url: '/form/field/' + id,
    method: 'put',
    data
  })
}

// 删除表单字段
export function delFormField(id) {
  return request({
    url: '/form/field/' + id,
    method: 'delete'
  })
}

// 获取表单数据
export function listFormData(formId, query) {
  return request({
    url: '/form/data/' + formId,
    method: 'get',
    params: query
  })
}

// 创建表单数据
export function addFormData(data) {
  return request({
    url: '/form/data',
    method: 'post',
    data
  })
}

// 更新表单数据
export function updateFormData(id, data) {
  return request({
    url: '/form/data/' + id,
    method: 'put',
    data
  })
}

// 删除表单数据
export function delFormData(id) {
  return request({
    url: '/form/data/' + id,
    method: 'delete'
  })
}