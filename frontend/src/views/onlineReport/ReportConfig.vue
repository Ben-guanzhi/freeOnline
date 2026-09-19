<template>
  <div class="online-report">
    <!-- 页面标题 -->
    <el-page-header :title="'报表配置管理'" />

    <!-- 搜索区域 -->
    <el-form :inline="true" :model="queryParams" class="query-form" size="default">
      <el-form-item label="报表名称">
        <el-input v-model="queryParams.reportName" placeholder="请输入报表名称" clearable @keyup.enter="debouncedGetList" style="width: 200px;"></el-input>
      </el-form-item>
      <el-form-item label="报表编码">
        <el-input v-model="queryParams.reportCode" placeholder="请输入报表编码" clearable @keyup.enter="debouncedGetList" style="width: 200px;"></el-input>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="debouncedGetList" :loading="loading">
          <el-icon><Search /></el-icon> 查询
        </el-button>
        <el-button @click="resetQuery">重置</el-button>
      </el-form-item>
    </el-form>

    <!-- 操作栏 -->
    <div class="operate-bar">
      <el-button type="primary" @click="handleAdd" size="default">
        <el-icon><Plus /></el-icon> 新增报表
      </el-button>
      <el-button type="success" @click="handleAIGenerate" size="default">
        <el-icon><MagicStick /></el-icon> AI生成SQL
      </el-button>
    </div>

    <!-- 表格 -->
    <el-table v-loading="loading" :data="tableList" border stripe style="width: 100%">
      <el-table-column label="序号" type="index" width="80" />
      <el-table-column label="报表名称" prop="reportName" min-width="180" />
      <el-table-column label="报表编码" prop="reportCode" min-width="150" />
      <el-table-column label="数据源" prop="dsName" min-width="120" />
      <el-table-column label="创建时间" prop="createTime" width="180" :formatter="formatDate" />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="scope">
          <el-button link type="primary" @click="handleEdit(scope.row)" size="small">编辑</el-button>
          <el-button link type="primary" @click="handlePreview(scope.row)" size="small">预览</el-button>
          <el-button link type="danger" @click="handleDelete(scope.row.id)" size="small">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination-container" style="margin-top: 20px; display: flex; justify-content: flex-end;">
      <el-pagination
        v-model:current-page="queryParams.pageNum"
        v-model:page-size="queryParams.pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="getList"
        @current-change="getList"
      />
    </div>

    <!-- 编辑弹窗 -->
    <ReportEdit
      v-if="open"
      :row="form"
      @close="open = false"
      @refresh="getList"
    />

    <!-- 空状态 -->
    <div v-if="!loading && tableList.length === 0" class="empty-state">
      <el-empty description="暂无报表数据" />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, MagicStick, Search } from '@element-plus/icons-vue'
import ReportEdit from './ReportEdit.vue'
import { listReport, delReport } from '@/api/onlineReport'
import { useRouter } from 'vue-router'
import { debounce } from '@/utils/debounce'

// 日期格式化函数
const formatDate = (row, column, cellValue) => {
  if (!cellValue) return ''
  const date = new Date(cellValue)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

const router = useRouter()
const tableList = ref([])
const total = ref(0)
const open = ref(false)
const form = ref({})
const loading = ref(false)

// 查询条件
const queryParams = reactive({
  pageNum: 1,
  pageSize: 10,
  reportName: '',
  reportCode: ''
})

// 获取列表
const getList = async () => {
  loading.value = true
  try {
    const res = await listReport(queryParams)
    // 确保tableList始终是一个数组
    tableList.value = Array.isArray(res.rows) ? res.rows : []
    total.value = res.total || 0
  } catch (error) {
    console.error('获取报表列表失败:', error)
    ElMessage.error('获取报表列表失败')
    // 发生错误时确保tableList是一个空数组
    tableList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 防抖处理的搜索
const debouncedGetList = debounce(getList, 300)

// 重置
const resetQuery = () => {
  queryParams.reportName = ''
  queryParams.reportCode = ''
  getList()
}

// 新增
const handleAdd = () => {
  form.value = {}
  open.value = true
}

// 编辑
const handleEdit = (row) => {
  form.value = { ...row }
  open.value = true
}

// 删除
const handleDelete = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这个报表吗？', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await delReport(id)
    ElMessage.success('删除成功')
    getList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除报表失败:', error)
      ElMessage.error('删除报表失败')
    }
  }
}

// 预览结果
const handlePreview = (row) => {
  router.push({ path: '/onlineReport/preview', query: { code: row.reportCode } })
}

// AI生成
const handleAIGenerate = () => {
  ElMessage.info('AI生成功能已接入，可直接输入需求生成SQL')
}

onMounted(() => {
  getList()
})
</script>

<style lang="scss" scoped>
@import './index.scss';

.operate-bar {
  margin: 16px 0;
}

.query-form {
  margin-bottom: 16px;
}
</style>