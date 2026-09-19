<template>
  <div class="online-report">
    <!-- 页面标题 -->
    <el-page-header :title="'数据源配置管理'" />

    <!-- 操作栏 -->
    <div class="operate-bar">
      <el-button type="primary" @click="handleAdd" size="default">
        <el-icon><Plus /></el-icon> 新增数据源
      </el-button>
    </div>

    <!-- 表格 -->
    <el-table v-loading="loading" :data="tableList" border stripe style="width: 100%">
      <el-table-column label="序号" type="index" width="80" />
      <el-table-column label="数据源名称" prop="name" min-width="180" />
      <el-table-column label="数据源编码" prop="code" min-width="150" />
      <el-table-column label="数据库类型" prop="dbType" min-width="120" />
      <el-table-column label="连接地址" prop="url" min-width="250" />
      <el-table-column label="用户名" prop="username" min-width="120" />
      <el-table-column label="创建时间" prop="createTime" width="180" :formatter="formatDate" />
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="scope">
          <el-button link type="primary" @click="handleEdit(scope.row)" size="small">编辑</el-button>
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
    <el-dialog v-model="openDialog" :title="form.id ? '编辑数据源' : '新增数据源'" width="60%" append-to-body>
      <el-form :model="form" label-width="120px" size="default">
        <el-form-item label="数据源名称" required>
          <el-input v-model="form.name" placeholder="请输入数据源名称" style="width: 100%" />
        </el-form-item>
        <el-form-item label="数据源编码" required>
          <el-input v-model="form.code" placeholder="请输入数据源编码" style="width: 100%" />
        </el-form-item>
        <el-form-item label="数据库类型" required>
          <el-select v-model="form.dbType" placeholder="请选择数据库类型" style="width: 100%">
            <el-option label="MySQL" value="mysql" />
            <el-option label="PostgreSQL" value="postgresql" />
            <el-option label="Oracle" value="oracle" />
            <el-option label="SQL Server" value="sqlserver" />
            <el-option label="MongoDB" value="mongodb" />
            <el-option label="ElasticSearch" value="elasticsearch" />
          </el-select>
        </el-form-item>
        <el-form-item label="连接地址" required>
          <el-input v-model="form.url" placeholder="请输入数据库连接地址" style="width: 100%" />
        </el-form-item>
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" placeholder="请输入数据库用户名" style="width: 100%" />
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input v-model="form.password" type="password" placeholder="请输入数据库密码" style="width: 100%" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入数据源描述" style="width: 100%" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="openDialog = false">取消</el-button>
        <el-button v-loading="loading" type="primary" @click="submit">确认保存</el-button>
      </template>
    </el-dialog>

    <!-- 空状态 -->
    <div v-if="!loading && tableList.length === 0" class="empty-state">
      <el-empty description="暂无数据源数据" />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { listDataSource, addDataSource, updateDataSource, delDataSource } from '@/api/onlineReport'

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

const tableList = ref([])
const total = ref(0)
const openDialog = ref(false)
const form = ref({})
const loading = ref(false)

// 查询条件
const queryParams = reactive({
  pageNum: 1,
  pageSize: 10
})

// 获取列表
const getList = async () => {
  loading.value = true
  try {
    const res = await listDataSource(queryParams)
    tableList.value = Array.isArray(res.rows) ? res.rows : []
    total.value = res.total || 0
  } catch (error) {
    console.error('获取数据源列表失败:', error)
    ElMessage.error('获取数据源列表失败')
    tableList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 新增
const handleAdd = () => {
  form.value = {}
  openDialog.value = true
}

// 编辑
const handleEdit = (row) => {
  form.value = { ...row }
  openDialog.value = true
}

// 删除
const handleDelete = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这个数据源吗？', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await delDataSource(id)
    ElMessage.success('删除成功')
    getList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除数据源失败:', error)
      ElMessage.error('删除数据源失败')
    }
  }
}

// 提交
const submit = async () => {
  if (!form.value.name || !form.value.code || !form.value.dbType || !form.value.url || !form.value.username) {
    return ElMessage.warning('请填写必填项')
  }

  loading.value = true
  try {
    if (form.value.id) {
      await updateDataSource(form.value)
      ElMessage.success('更新成功')
    } else {
      await addDataSource(form.value)
      ElMessage.success('新增成功')
    }
    openDialog.value = false
    getList()
  } catch (error) {
    console.error('保存数据源失败:', error)
    ElMessage.error('保存数据源失败')
  } finally {
    loading.value = false
  }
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
</style>