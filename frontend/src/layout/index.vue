<template>
  <div class="layout">
    <header class="header">
      <h1>报表配置系统</h1>
    </header>
    <div class="main">
      <aside class="sidebar">
        <el-menu
          :default-active="activeMenu"
          class="el-menu-vertical-demo"
          @select="handleSelect"
        >
          <el-menu-item index="/onlineReport/config">
            <el-icon><Setting /></el-icon>
            <span>报表配置</span>
          </el-menu-item>
          <el-menu-item index="/onlineReport/dataSource">
            <el-icon><Folder /></el-icon>
            <span>数据源配置</span>
          </el-menu-item>
        </el-menu>
      </aside>
      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Setting, Folder } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const activeMenu = ref('/onlineReport/config')

const handleSelect = (key) => {
  router.push(key)
}

onMounted(() => {
  activeMenu.value = route.path
})
</script>

<style lang="scss" scoped>
.layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  
  .header {
    height: 60px;
    background-color: #409eff;
    color: white;
    display: flex;
    align-items: center;
    padding: 0 20px;
    font-size: 18px;
    font-weight: bold;
  }
  
  .main {
    flex: 1;
    display: flex;
    overflow: hidden;
    
    .sidebar {
      width: 200px;
      background-color: #f5f7fa;
      border-right: 1px solid #e4e7ed;
      
      .el-menu {
        height: 100%;
        border-right: none;
      }
    }
    
    .content {
      flex: 1;
      padding: 20px;
      overflow-y: auto;
    }
  }
}
</style>