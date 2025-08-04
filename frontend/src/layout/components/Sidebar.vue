// 侧边栏组件
<template>
  <div class="app-sidebar" :class="{ 'is-collapse': collapse }">
    <!-- Logo区域 -->
    <div class="sidebar-logo" v-if="showLogo">
      <router-link to="/dashboard" class="logo-link">
        <img v-if="!collapse" src="/logo.svg" alt="Logo" class="logo-image" />
        <img v-else src="/logo-mini.svg" alt="Logo" class="logo-mini" />
        <h1 v-if="!collapse" class="logo-title">智慧物业</h1>
      </router-link>
    </div>

    <!-- 菜单区域 -->
    <el-scrollbar class="sidebar-menu-container">
      <el-menu
        :default-active="activeMenu"
        :collapse="collapse"
        :unique-opened="true"
        :collapse-transition="true"
        mode="vertical"
        class="sidebar-menu"
        @select="handleMenuSelect"
      >
        <!-- 首页 -->
        <el-menu-item index="/dashboard" @click="handleMenuClick('/dashboard')">
          <el-icon><House /></el-icon>
          <template #title>首页</template>
        </el-menu-item>

        <!-- 工单管理 -->
        <el-sub-menu index="work-orders">
          <template #title>
            <el-icon><Document /></el-icon>
            <span>工单管理</span>
          </template>
          <el-menu-item index="/work-orders" @click="handleMenuClick('/work-orders')">
            <el-icon><List /></el-icon>
            <template #title>工单列表</template>
          </el-menu-item>
          <el-menu-item index="/work-orders/create" @click="handleMenuClick('/work-orders/create')">
            <el-icon><Plus /></el-icon>
            <template #title>创建工单</template>
          </el-menu-item>
          <el-menu-item 
            v-if="hasPermission(['admin', 'staff'])" 
            index="/work-orders/manage" 
            @click="handleMenuClick('/work-orders/manage')"
          >
            <el-icon><Setting /></el-icon>
            <template #title>工单管理</template>
          </el-menu-item>
        </el-sub-menu>

        <!-- 公告管理 -->
        <el-sub-menu index="announcements">
          <template #title>
            <el-icon><Bell /></el-icon>
            <span>公告管理</span>
          </template>
          <el-menu-item index="/announcements" @click="handleMenuClick('/announcements')">
            <el-icon><List /></el-icon>
            <template #title>公告列表</template>
          </el-menu-item>
          <el-menu-item 
            v-if="hasPermission(['admin', 'staff'])" 
            index="/announcements/create" 
            @click="handleMenuClick('/announcements/create')"
          >
            <el-icon><Plus /></el-icon>
            <template #title>发布公告</template>
          </el-menu-item>
        </el-sub-menu>

        <!-- 聊天沟通 -->
        <el-menu-item index="/chat" @click="handleMenuClick('/chat')">
          <el-icon><ChatDotRound /></el-icon>
          <template #title>聊天沟通</template>
        </el-menu-item>

        <!-- 社区管理 -->
        <el-sub-menu v-if="hasPermission(['admin', 'staff'])" index="community">
          <template #title>
            <el-icon><OfficeBuilding /></el-icon>
            <span>社区管理</span>
          </template>
          <el-menu-item index="/community/list" @click="handleMenuClick('/community/list')">
            <el-icon><List /></el-icon>
            <template #title>社区列表</template>
          </el-menu-item>
          <el-menu-item index="/community/buildings" @click="handleMenuClick('/community/buildings')">
            <el-icon><OfficeBuilding /></el-icon>
            <template #title>楼栋管理</template>
          </el-menu-item>
          <el-menu-item index="/community/units" @click="handleMenuClick('/community/units')">
            <el-icon><Key /></el-icon>
            <template #title>房屋管理</template>
          </el-menu-item>
        </el-sub-menu>

        <!-- 用户管理 -->
        <el-sub-menu v-if="hasPermission(['admin'])" index="users">
          <template #title>
            <el-icon><User /></el-icon>
            <span>用户管理</span>
          </template>
          <el-menu-item index="/users/list" @click="handleMenuClick('/users/list')">
            <el-icon><List /></el-icon>
            <template #title>用户列表</template>
          </el-menu-item>
          <el-menu-item index="/users/roles" @click="handleMenuClick('/users/roles')">
            <el-icon><UserFilled /></el-icon>
            <template #title>角色管理</template>
          </el-menu-item>
        </el-sub-menu>

        <!-- 数据统计 -->
        <el-menu-item 
          v-if="hasPermission(['admin', 'staff'])" 
          index="/statistics" 
          @click="handleMenuClick('/statistics')"
        >
          <el-icon><DataAnalysis /></el-icon>
          <template #title>数据统计</template>
        </el-menu-item>

        <!-- 系统设置 -->
        <el-sub-menu v-if="hasPermission(['admin'])" index="settings">
          <template #title>
            <el-icon><Setting /></el-icon>
            <span>系统设置</span>
          </template>
          <el-menu-item index="/settings/system" @click="handleMenuClick('/settings/system')">
            <el-icon><Tools /></el-icon>
            <template #title>系统配置</template>
          </el-menu-item>
          <el-menu-item index="/settings/logs" @click="handleMenuClick('/settings/logs')">
            <el-icon><Document /></el-icon>
            <template #title>操作日志</template>
          </el-menu-item>
        </el-sub-menu>

        <!-- 个人中心 -->
        <el-menu-item index="/profile" @click="handleMenuClick('/profile')">
          <el-icon><UserFilled /></el-icon>
          <template #title>个人中心</template>
        </el-menu-item>
      </el-menu>
    </el-scrollbar>

    <!-- 折叠按钮 -->
    <div class="sidebar-toggle" @click="toggleSidebar">
      <el-icon>
        <Fold v-if="!collapse" />
        <Expand v-else />
      </el-icon>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  House,
  Document,
  List,
  Plus,
  Bell,
  ChatDotRound,
  OfficeBuilding,
  User,
  UserFilled,
  DataAnalysis,
  Setting,
  Tools,
  Key,
  Fold,
  Expand
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { useSettingsStore } from '@/stores/settings'

interface Props {
  collapse: boolean
}

const props = defineProps<Props>()
const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const settingsStore = useSettingsStore()

// 显示Logo
const showLogo = computed(() => settingsStore.layout.sidebarLogo)

// 当前激活的菜单
const activeMenu = computed(() => {
  const { path } = route
  if (path.startsWith('/work-orders')) {
    return path
  }
  if (path.startsWith('/announcements')) {
    return path
  }
  if (path.startsWith('/community')) {
    return path
  }
  if (path.startsWith('/users')) {
    return path
  }
  if (path.startsWith('/settings')) {
    return path
  }
  return path
})

// 权限检查
const hasPermission = (roles: string[]) => {
  const userRole = userStore.userInfo?.role
  return userRole && roles.includes(userRole)
}

// 处理菜单选择
const handleMenuSelect = (index: string) => {
  console.log('Menu selected:', index)
}

// 处理菜单点击
const handleMenuClick = (path: string) => {
  if (route.path !== path) {
    router.push(path)
  }
}

// 切换侧边栏
const toggleSidebar = () => {
  settingsStore.toggleSidebar()
}
</script>

<style scoped>
.app-sidebar {
  height: 100%;
  background: #fff;
  border-right: 1px solid var(--el-border-color-light);
  display: flex;
  flex-direction: column;
  transition: width 0.3s ease;
}

.sidebar-logo {
  height: 60px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  background: #fff;
}

.logo-link {
  display: flex;
  align-items: center;
  gap: 12px;
  text-decoration: none;
  color: inherit;
  width: 100%;
}

.logo-image,
.logo-mini {
  width: 32px;
  height: 32px;
  object-fit: contain;
}

.logo-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
  white-space: nowrap;
}

.sidebar-menu-container {
  flex: 1;
  background: #fff;
}

.sidebar-menu {
  border-right: none;
  background: #fff;
  height: 100%;
}

.sidebar-menu .el-menu-item,
.sidebar-menu .el-sub-menu__title {
  height: 48px;
  line-height: 48px;
  color: var(--el-text-color-primary);
  border-radius: 0;
  margin: 0;
}

.sidebar-menu .el-menu-item:hover,
.sidebar-menu .el-sub-menu__title:hover {
  background-color: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}

.sidebar-menu .el-menu-item.is-active {
  background-color: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  border-right: 3px solid var(--el-color-primary);
}

.sidebar-menu .el-sub-menu .el-menu-item {
  height: 40px;
  line-height: 40px;
  padding-left: 60px !important;
  background: #f8f9fa;
}

.sidebar-menu .el-sub-menu .el-menu-item:hover {
  background-color: var(--el-color-primary-light-9);
}

.sidebar-menu .el-sub-menu .el-menu-item.is-active {
  background-color: var(--el-color-primary-light-8);
  color: var(--el-color-primary);
  border-right: 3px solid var(--el-color-primary);
}

.sidebar-toggle {
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-top: 1px solid var(--el-border-color-lighter);
  background: #fff;
  cursor: pointer;
  color: var(--el-text-color-regular);
  transition: all 0.2s ease;
}

.sidebar-toggle:hover {
  background: var(--el-fill-color-light);
  color: var(--el-color-primary);
}

/* 折叠状态 */
.app-sidebar.is-collapse .sidebar-logo {
  padding: 0;
  justify-content: center;
}

.app-sidebar.is-collapse .logo-title {
  display: none;
}

.app-sidebar.is-collapse .sidebar-menu .el-sub-menu .el-menu-item {
  padding-left: 20px !important;
}

/* 滚动条样式 */
:deep(.el-scrollbar__bar) {
  opacity: 0;
  transition: opacity 0.3s ease;
}

.sidebar-menu-container:hover :deep(.el-scrollbar__bar) {
  opacity: 1;
}

:deep(.el-scrollbar__thumb) {
  background-color: var(--el-border-color);
  border-radius: 4px;
}

/* 子菜单样式 */
:deep(.el-sub-menu .el-menu) {
  background-color: #f8f9fa;
}

:deep(.el-sub-menu__title) {
  font-weight: 500;
}

/* 菜单图标 */
.sidebar-menu .el-icon {
  margin-right: 8px;
  font-size: 16px;
}

/* 响应式 */
@media (max-width: 768px) {
  .app-sidebar {
    position: fixed;
    left: 0;
    top: 60px;
    height: calc(100vh - 60px);
    z-index: 998;
    transform: translateX(-100%);
    transition: transform 0.3s ease;
  }
  
  .app-sidebar:not(.is-collapse) {
    transform: translateX(0);
    box-shadow: 2px 0 8px rgba(0, 0, 0, 0.1);
  }
}
</style>
