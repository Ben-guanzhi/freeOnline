import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/layout/index.vue'

const routes = [
  {
    path: '/',
    redirect: '/onlineReport/config'
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/Login.vue'),
    meta: { title: '登录' }
  },
  {
    path: '/onlineReport',
    component: Layout,
    redirect: '/onlineReport/config',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'config',
        name: 'ReportConfig',
        component: () => import('@/views/onlineReport/ReportConfig.vue'),
        meta: { title: '报表配置' }
      },
      {
        path: 'preview',
        name: 'ReportPreview',
        component: () => import('@/views/onlineReport/ReportPreview.vue'),
        meta: { title: '报表预览' }
      },
      {
        path: 'dataSource',
        name: 'DataSourceConfig',
        component: () => import('@/views/onlineReport/DataSourceConfig.vue'),
        meta: { title: '数据源配置' }
      }
    ]
  },
  {
    path: '/form',
    component: Layout,
    redirect: '/form/config',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'config',
        name: 'FormConfig',
        component: () => import('@/views/form/FormConfig.vue'),
        meta: { title: '表单管理' }
      },
      {
        path: 'design/:id',
        name: 'FormDesign',
        component: () => import('@/views/form/FormDesign.vue'),
        meta: { title: '表单设计' }
      }
    ]
  },
  {
    path: '/sqlGenerator',
    component: Layout,
    redirect: '/sqlGenerator/index',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'index',
        name: 'SQLGenerator',
        component: () => import('@/views/sqlGenerator/SQLGenerator.vue'),
        meta: { title: 'SQL生成器' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由前置守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  if (to.meta.title) {
    document.title = to.meta.title + ' - 报表配置系统'
  }
  
  // 检查是否需要认证
  if (to.meta.requiresAuth) {
    const token = localStorage.getItem('token')
    if (!token) {
      next('/login')
    } else {
      next()
    }
  } else {
    next()
  }
})

export default router