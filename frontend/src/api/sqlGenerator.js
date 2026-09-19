import request from '@/utils/request'

// SQL验证
export function validateSQL(data) {
  return request({
    url: '/api/sql/validate',
    method: 'post',
    data
  })
}

// SQL执行
export function executeSQL(data) {
  return request({
    url: '/api/sql/execute',
    method: 'post',
    data
  })
}

// 获取表列表
export function getTables() {
  return request({
    url: '/api/tables',
    method: 'get'
  })
}

// 获取表详情
export function getTableDetails(tableName) {
  return request({
    url: `/api/tables/${tableName}`,
    method: 'get'
  })
}

// 获取查询历史
export function getQueryHistory() {
  return request({
    url: '/api/sql/history',
    method: 'get'
  })
}

// 登录
export function login(data) {
  return request({
    url: '/api/login',
    method: 'post',
    data
  })
}

// 注册
export function register(data) {
  return request({
    url: '/api/register',
    method: 'post',
    data
  })
}

// 获取用户信息
export function getProfile() {
  return request({
    url: '/api/user/profile',
    method: 'get'
  })
}

// 修改密码
export function changePassword(data) {
  return request({
    url: '/api/user/password',
    method: 'put',
    data
  })
}

// 获取安全配置
export function getSecurityConfig() {
  return request({
    url: '/api/config/security',
    method: 'get'
  })
}
