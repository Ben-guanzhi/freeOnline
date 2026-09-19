<template>
  <el-dialog v-model="openDialog" :title="form.id ? '编辑报表' : '新增报表'" width="80%" append-to-body>
    <el-form :model="form" label-width="120px" size="default">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-form-item label="报表名称" required>
            <el-input v-model="form.reportName" placeholder="请输入报表名称" style="width: 100%" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item label="报表编码" required>
            <el-input v-model="form.reportCode" placeholder="请输入唯一编码" style="width: 100%" />
          </el-form-item>
        </el-col>
      </el-row>
      
      <el-row :gutter="20">
        <el-col :span="24">
          <el-form-item label="数据源" required>
            <el-select v-model="form.dsName" placeholder="请选择数据源" style="width: 100%">
              <el-option v-for="item in dataSourceList" :key="item.id" :label="item.name" :value="item.name" />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="20">
        <el-col :span="24">
          <el-form-item label="SQL语句" required>
            <el-input
              v-model="form.reportSql"
              type="textarea"
              :rows="6"
              placeholder="请输入查询SQL，例如: SELECT * FROM table"
              class="sql-textarea"
              style="width: 100%"
            />
            <div style="margin-top: 10px; display: flex; gap: 10px;">
              <el-button v-loading="loading" type="primary" @click="handleParse" size="default">
                <el-icon><Document /></el-icon> 解析生成字段
              </el-button>
              <el-button v-loading="loading" type="success" @click="handleTest" size="default">
                <el-icon><Check /></el-icon> 测试运行
              </el-button>
            </div>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="20">
        <el-col :span="24">
          <el-form-item label="字段配置">
            <el-table :data="fieldList" border style="width: 100%">
              <el-table-column label="字段名" prop="fieldName" min-width="150" />
              <el-table-column label="显示文本" prop="fieldText" min-width="150">
                <template #default="scope">
                  <el-input v-model="scope.row.fieldText" placeholder="请输入显示文本" size="small" />
                </template>
              </el-table-column>
              <el-table-column label="宽度" prop="width" width="100">
                <template #default="scope">
                  <el-input-number v-model="scope.row.width" :min="80" :max="500" size="small" />
                </template>
              </el-table-column>
              <el-table-column label="是否显示" prop="isShow" width="100">
                <template #default="scope">
                  <el-switch v-model="scope.row.isShow" size="small" />
                </template>
              </el-table-column>
            </el-table>
            <div v-if="fieldList.length === 0" style="margin-top: 10px; color: #909399; font-size: 14px;">
              请先输入SQL语句并点击"解析生成字段"按钮
            </div>
          </el-form-item>
        </el-col>
      </el-row>
    </el-form>

    <template #footer>
      <el-button @click="openDialog = false" size="default">取消</el-button>
      <el-button v-loading="loading" type="primary" @click="submit" size="default">确认保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, watch, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Document, Check } from '@element-plus/icons-vue'
import { addReport, updateReport, parseSql, testSql, listDataSource } from '@/api/onlineReport'

const props = defineProps({ row: Object })
const emit = defineEmits(['close', 'refresh'])

const openDialog = ref(true)
const form = reactive({})
const fieldList = ref([])
const loading = ref(false)
const dataSourceList = ref([])

// 获取数据源列表
const getDataSourceList = async () => {
  try {
    const res = await listDataSource({ pageNum: 1, pageSize: 100 })
    if (res.rows) {
      dataSourceList.value = res.rows
    }
  } catch (error) {
    console.error('获取数据源列表失败:', error)
  }
}

onMounted(() => {
  getDataSourceList()
})

watch(() => props.row, (val) => {
  Object.assign(form, val || {})
}, { immediate: true })

// 解析SQL生成字段
const handleParse = async () => {
  if (!form.reportSql) return ElMessage.warning('请输入SQL')
  loading.value = true
  try {
    const res = await parseSql(form.reportSql)
    if (res.fields) {
      fieldList.value = res.fields.map(field => ({
        fieldName: field.fieldName,
        fieldText: field.displayName,
        width: 120,
        isShow: true
      }))
      ElMessage.success('解析成功')
    } else {
      ElMessage.error('解析SQL失败')
    }
  } catch (error) {
    console.error('解析SQL失败:', error)
    ElMessage.error('解析SQL失败')
  } finally {
    loading.value = false
  }
}

// 测试SQL
const handleTest = async () => {
  if (!form.reportSql) return ElMessage.warning('请输入SQL')
  loading.value = true
  try {
    const res = await testSql({ sql: form.reportSql })
    if (res.success) {
      ElMessage.success('运行成功，返回 ' + res.data.length + ' 条数据')
    } else {
      ElMessage.error('测试SQL失败')
    }
  } catch (error) {
    console.error('测试SQL失败:', error)
    ElMessage.error('测试SQL失败')
  } finally {
    loading.value = false
  }
}

// 提交
const submit = async () => {
  // 表单验证
  if (!form.reportName) return ElMessage.warning('请输入报表名称')
  if (!form.reportCode) return ElMessage.warning('请输入报表编码')
  if (!form.dsName) return ElMessage.warning('请选择数据源')
  if (!form.reportSql) return ElMessage.warning('请输入SQL语句')
  
  loading.value = true
  try {
    // 准备提交数据
    const submitData = {
      Code: form.reportCode,
      Name: form.reportName,
      DataSource: form.dsName,
      SQL: form.reportSql,
      Details: fieldList.value.map(field => ({
        FieldName: field.fieldName,
        DisplayName: field.fieldText
      })),
      Params: []
    }
    
    if (form.id) {
      await updateReport({ id: form.id, ...submitData })
    } else {
      await addReport(submitData)
    }
    ElMessage.success('保存成功')
    emit('refresh')
    emit('close')
  } catch (error) {
    console.error('保存报表失败:', error)
    ElMessage.error('保存报表失败')
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.sql-textarea {
  font-family: 'Courier New', Courier, monospace;
}
</style>