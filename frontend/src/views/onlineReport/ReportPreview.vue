<template>
  <div class="online-report">
    <div class="operate-bar">
      <el-button v-loading="loading" type="primary" @click="getData">刷新数据</el-button>
      <el-button type="success">导出Excel</el-button>
    </div>

    <el-table v-loading="loading" :data="tableData" border stripe>
      <el-table-column
        v-for="item in columns"
        :key="item.fieldName"
        :label="item.fieldText"
        :prop="item.fieldName"
        :width="item.width"
      />
    </el-table>

    <div v-if="!loading && tableData.length === 0" class="empty-state">
      <el-empty description="暂无数据" />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { previewReport } from '@/api/onlineReport'

const route = useRoute()
const tableData = ref([])
const columns = ref([])
const loading = ref(false)

const getData = async () => {
  const code = route.query.code
  console.log('报表编码:', code)
  if (!code) return ElMessage.warning('缺少报表编码')
  
  loading.value = true
  try {
    console.log('开始请求预览数据...')
    const res = await previewReport(code)
    console.log('预览数据响应:', res)
    
    // 兼容不同的响应格式
    if (res.success !== false) {
      // 确保 data 是数组
      const data = Array.isArray(res.data) ? res.data : []
      tableData.value = data
      console.log('表格数据:', tableData.value)
      // 自动生成列配置
      if (data.length > 0) {
        columns.value = Object.keys(data[0]).map(key => ({
          fieldName: key,
          fieldText: key,
          width: 120
        }))
        console.log('列配置:', columns.value)
      }
    } else {
      ElMessage.error('获取报表数据失败')
    }
  } catch (error) {
    console.error('获取报表数据失败:', error)
    ElMessage.error('获取报表数据失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  getData()
})
</script>

<style lang="scss" scoped>
@import './index.scss';

.operate-bar {
  margin-bottom: 16px;
}

.empty-state {
  margin-top: 40px;
  text-align: center;
}
</style>