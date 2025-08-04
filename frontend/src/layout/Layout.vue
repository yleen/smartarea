// 主要布局组件
<template>
  <div class="app-layout">
    <!-- 头部导航 -->
    <el-header class="app-header" height="60px">
      <AppHeader />
    </el-header>

    <el-container class="app-body">
      <!-- 侧边栏 -->
      <el-aside class="app-sidebar" :width="isCollapse ? '64px' : '200px'">
        <AppSidebar :collapse="isCollapse" />
      </el-aside>

      <!-- 主内容区域 -->
      <el-main class="app-main">
        <div class="main-content">
          <!-- 面包屑导航 -->
          <div class="breadcrumb-container" v-if="showBreadcrumb">
            <el-breadcrumb separator="/">
              <el-breadcrumb-item 
                v-for="item in breadcrumbList" 
                :key="item.path"
                :to="item.path === route.path ? undefined : item.path"
              >
                {{ item.title }}
              </el-breadcrumb-item>
            </el-breadcrumb>
          </div>

          <!-- 页面内容 -->
          <div class="page-content">
            <router-view v-slot="{ Component, route: currentRoute }">
              <transition name="fade-slide" mode="out-in">
                <keep-alive :include="cachedViews">
                  <component :is="Component" :key="currentRoute.fullPath" />
                </keep-alive>
              </transition>
            </router-view>
          </div>
        </div>
      </el-main>
    </el-container>

    <!-- 返回顶部 -->
    <el-backtop :right="30" :bottom="30" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useSettingsStore } from '@/stores/settings'
import AppHeader from './components/Header.vue'
import AppSidebar from './components/Sidebar.vue'

const route = useRoute()
const settingsStore = useSettingsStore()

// 侧边栏折叠状态
const isCollapse = computed(() => settingsStore.sidebarCollapse)

// 缓存的视图组件
const cachedViews = computed(() => settingsStore.cachedViews)

// 是否显示面包屑
const showBreadcrumb = computed(() => {
  return route.meta.showBreadcrumb !== false && breadcrumbList.value.length > 1
})

// 面包屑列表
const breadcrumbList = computed(() => {
  const matched = route.matched.filter(item => item.meta && item.meta.title)
  const breadcrumbs = matched.map(item => ({
    path: item.path,
    title: item.meta?.title || ''
  }))
  
  // 如果第一个不是首页，添加首页
  if (breadcrumbs.length > 0 && breadcrumbs[0].path !== '/dashboard') {
    breadcrumbs.unshift({
      path: '/dashboard',
      title: '首页'
    })
  }
  
  return breadcrumbs
})

// 监听路由变化，更新缓存视图
watch(
  () => route.name,
  (newName) => {
    if (newName && route.meta?.keepAlive) {
      settingsStore.addCachedView(newName as string)
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.app-layout {
  height: 100vh;
  width: 100%;
}

.app-header {
  background: #fff;
  border-bottom: 1px solid var(--el-border-color-light);
  padding: 0;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  z-index: 1000;
}

.app-body {
  height: calc(100vh - 60px);
}

.app-sidebar {
  background: #fff;
  border-right: 1px solid var(--el-border-color-light);
  transition: width 0.3s ease;
  overflow: hidden;
}

.app-main {
  background: #f5f5f5;
  padding: 0;
  overflow: auto;
}

.main-content {
  min-height: 100%;
  padding: 16px;
}

.breadcrumb-container {
  background: #fff;
  padding: 12px 16px;
  margin-bottom: 16px;
  border-radius: 6px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.02);
}

.page-content {
  background: #fff;
  border-radius: 6px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.02);
  min-height: calc(100vh - 140px);
}

/* 页面切换动画 */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.3s ease;
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translateX(30px);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translateX(-30px);
}

/* 响应式布局 */
@media (max-width: 768px) {
  .app-sidebar {
    position: fixed;
    height: 100%;
    z-index: 999;
    transform: translateX(v-bind(isCollapse ? '-100%' : '0'));
  }
  
  .app-main {
    margin-left: 0;
  }
  
  .main-content {
    padding: 12px;
  }
  
  .breadcrumb-container {
    margin-bottom: 12px;
    padding: 8px 12px;
  }
}
</style>
