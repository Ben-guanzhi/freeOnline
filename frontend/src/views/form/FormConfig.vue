<template>
  <div class="form-config">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>表单管理</span>
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon> 新增表单
          </el-button>
        </div>
      </template>
      <el-table :data="formList" style="width: 100%" border>
        <el-table-column prop="formName" label="表单名称" min-width="180" />
        <el-table-column prop="formCode" label="表单编码" min-width="150" />
        <el-table-column prop="description" label="描述" min-width="200" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'active' ? 'success' : 'info'">
              {{ scope.row.status === 'active' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">
              <el-icon><Edit /></el-icon> 编辑
            </el-button>
            <el-button size="small" type="primary" @click="handleDesign(scope.row)">
              <el-icon><Setting /></el-icon> 设计
            </el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row)">
              <el-icon><Delete /></el-icon> 删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新增/编辑表单对话框 -->
    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑表单' : '新增表单'" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="表单名称" required>
          <el-input v-model="form.formName" placeholder="请输入表单名称" />
        </el-form-item>
        <el-form-item label="表单编码" required>
          <el-input v-model="form.formCode" placeholder="请输入表单编码" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入表单描述" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" placeholder="请选择状态">
            <el-option label="启用" value="active" />
            <el-option label="禁用" value="inactive" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="loading">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Setting, Delete } from '@element-plus/icons-vue'
import { listForm, addForm, updateForm, delForm } from '@/api/onlineReport'

const formList = ref([])
const dialogVisible = ref(false)
const loading = ref(false)
const form = ref({})

const getFormList = async () => {
  try {
    const res = await listForm({})
    if (res.rows) {
      formList.value = res.rows
    }
  } catch (error) {
    console.error('获取表单列表失败:', error)
    ElMessage.error('获取表单列表失败')
  }
}

const handleAdd = () => {
  form.value = {
    id: '',
    formName: '',
    formCode: '',
    description: '',
    status: 'active'
  }
  dialogVisible.value = true
}

const handleEdit = (row) => {
  form.value = { ...row }
  dialogVisible.value = true
}

const handleDesign = (row) => {
  // 跳转到表单设计页面
  window.location.href = `#/form/design/${row.id}`
}

const handleDelete = (row) => {
  ElMessageBox.confirm(`确定要删除表单 ${row.formName} 吗？`, '警告', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await delForm(row.id)
      ElMessage.success('删除成功')
      getFormList()
    } catch (error) {
      console.error('删除表单失败:', error)
      ElMessage.error('删除表单失败')
    }
  }).catch(() => {})
}

const handleSubmit = async () => {
  if (!form.value.formName || !form.value.formCode) {
    return ElMessage.warning('请输入表单名称和编码')
  }
  loading.value = true
  try {
    if (form.value.id) {
      await updateForm(form.value.id, form.value)
      ElMessage.success('更新成功')
    } else {
      form.value.id = Date.now().toString()
      await addForm(form.value)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    getFormList()
  } catch (error) {
    console.error('保存表单失败:', error)
    ElMessage.error('保存表单失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  getFormList()
})
</script>

<style lang="scss" scoped>
.form-config {
  padding: 20px;
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
