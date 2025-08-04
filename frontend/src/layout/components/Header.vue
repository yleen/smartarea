// 应用头部组件
<template>
  <div class="app-header">
    <div class="header-left">
      <!-- 菜单折叠按钮 -->
      <div class="collapse-btn" @click="toggleSidebar">
        <el-icon size="20">
          <Fold v-if="!settingsStore.sidebarCollapse" />
          <Expand v-else />
        </el-icon>
      </div>

      <!-- Logo和标题 -->
      <div class="logo-section">
        <img src="/logo.svg" alt="智慧物业" class="logo" />
        <h1 class="title">智慧物业管理系统</h1>
      </div>
    </div>

    <div class="header-right">
      <!-- 全屏按钮 -->
      <div class="header-action" @click="toggleFullscreen">
        <el-icon size="18">
          <FullScreen />
        </el-icon>
      </div>

      <!-- 消息通知 -->
      <el-dropdown class="header-action notification-dropdown" trigger="click">
        <div class="notification-btn">
          <el-badge :value="unreadCount" :hidden="unreadCount === 0" :max="99">
            <el-icon size="18">
              <Bell />
            </el-icon>
          </el-badge>
        </div>
        <template #dropdown>
          <el-dropdown-menu>
            <div class="notification-panel">
              <div class="notification-header">
                <span>消息通知</span>
                <el-button 
                  type="primary" 
                  size="small" 
                  text 
                  @click="markAllAsRead"
                  :disabled="unreadCount === 0"
                >
                  全部已读
                </el-button>
              </div>
              <div class="notification-list">
                <div 
                  v-for="notification in notifications" 
                  :key="notification.id"
                  class="notification-item"
                  :class="{ unread: !notification.is_read }"
                  @click="handleNotificationClick(notification)"
                >
                  <div class="notification-icon">
                    <el-icon>
                      <ChatDotRound v-if="notification.type === 'message'" />
                      <Document v-else-if="notification.type === 'work_order'" />
                      <Bell v-else />
                    </el-icon>
                  </div>
                  <div class="notification-content">
                    <div class="notification-title">{{ notification.title }}</div>
                    <div class="notification-desc">{{ notification.content }}</div>
                    <div class="notification-time">{{ formatTime(notification.created_at) }}</div>
                  </div>
                </div>
                <div v-if="notifications.length === 0" class="no-notifications">
                  暂无消息通知
                </div>
              </div>
              <div class="notification-footer">
                <el-button type="primary" text @click="goToNotifications">
                  查看全部
                </el-button>
              </div>
            </div>
          </el-dropdown-menu>
        </template>
      </el-dropdown>

      <!-- 用户信息 -->
      <el-dropdown class="header-action user-dropdown" trigger="click">
        <div class="user-info">
          <el-avatar :size="32" :src="userStore.userInfo?.avatar">
            <el-icon><User /></el-icon>
          </el-avatar>
          <span class="username">{{ userStore.userInfo?.real_name || userStore.userInfo?.username }}</span>
          <el-icon class="dropdown-icon"><ArrowDown /></el-icon>
        </div>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item @click="goToProfile">
              <el-icon><User /></el-icon>
              个人中心
            </el-dropdown-item>
            <el-dropdown-item @click="goToSettings">
              <el-icon><Setting /></el-icon>
              系统设置
            </el-dropdown-item>
            <el-dropdown-item divided @click="handleLogout">
              <el-icon><SwitchButton /></el-icon>
              退出登录
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import {
  Fold,
  Expand,
  FullScreen,
  Bell,
  User,
  ArrowDown,
  Setting,
  SwitchButton,
  ChatDotRound,
  Document
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { useSettingsStore } from '@/stores/settings'
import { formatRelativeTime } from '@/utils/date'
import { showMessage } from '@/utils/message'

const router = useRouter()
const userStore = useUserStore()
const settingsStore = useSettingsStore()

// 通知相关数据
const notifications = ref([])
const unreadCount = computed(() => 
  notifications.value.filter(n => !n.is_read).length
)

// 切换侧边栏
const toggleSidebar = () => {
  settingsStore.toggleSidebar()
}

// 切换全屏
const toggleFullscreen = () => {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

// 格式化时间
const formatTime = (time: string) => {
  return formatRelativeTime(time)
}

// 处理通知点击
const handleNotificationClick = (notification: any) => {
  // 标记为已读
  if (!notification.is_read) {
    // TODO: 调用API标记通知为已读
    notification.is_read = true
  }

  // 根据通知类型跳转到相应页面
  switch (notification.type) {
    case 'work_order':
      router.push(`/work-orders/${notification.related_id}`)
      break
    case 'message':
      router.push('/chat')
      break
    case 'announcement':
      router.push(`/announcements/${notification.related_id}`)
      break
    default:
      break
  }
}

// 标记全部已读
const markAllAsRead = () => {
  // TODO: 调用API标记所有通知为已读
  notifications.value.forEach(n => n.is_read = true)
  showMessage.success('所有通知已标记为已读')
}

// 跳转到通知列表
const goToNotifications = () => {
  router.push('/notifications')
}

// 跳转到个人中心
const goToProfile = () => {
  router.push('/profile')
}

// 跳转到系统设置
const goToSettings = () => {
  router.push('/settings')
}

// 处理退出登录
const handleLogout = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要退出登录吗？',
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await userStore.logout()
    showMessage.success('已退出登录')
    router.push('/login')
  } catch (error) {
    // 用户取消操作
  }
}

// 加载通知数据
const loadNotifications = async () => {
  try {
    // TODO: 调用API获取通知列表
    // const response = await notificationAPI.getList({ page_size: 10 })
    // notifications.value = response.data
  } catch (error) {
    console.error('加载通知失败:', error)
  }
}

onMounted(() => {
  loadNotifications()
})
</script>

<style scoped>
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100%;
  padding: 0 16px;
  background: #fff;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.collapse-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  cursor: pointer;
  border-radius: 4px;
  color: var(--el-text-color-regular);
  transition: all 0.2s ease;
}

.collapse-btn:hover {
  background: var(--el-fill-color-light);
  color: var(--el-color-primary);
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo {
  width: 32px;
  height: 32px;
}

.title {
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.header-action {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  cursor: pointer;
  border-radius: 6px;
  color: var(--el-text-color-regular);
  transition: all 0.2s ease;
}

.header-action:hover {
  background: var(--el-fill-color-light);
  color: var(--el-color-primary);
}

.notification-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 8px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.user-info:hover {
  background: var(--el-fill-color-light);
}

.username {
  font-size: 14px;
  color: var(--el-text-color-primary);
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dropdown-icon {
  font-size: 12px;
  color: var(--el-text-color-regular);
  transition: transform 0.2s ease;
}

.user-dropdown:hover .dropdown-icon {
  transform: rotate(180deg);
}

/* 通知面板样式 */
.notification-panel {
  width: 320px;
  max-height: 400px;
}

.notification-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  font-weight: 600;
}

.notification-list {
  max-height: 300px;
  overflow-y: auto;
}

.notification-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px 16px;
  cursor: pointer;
  transition: background 0.2s ease;
  border-left: 3px solid transparent;
}

.notification-item:hover {
  background: var(--el-fill-color-lighter);
}

.notification-item.unread {
  background: var(--el-color-primary-light-9);
  border-left-color: var(--el-color-primary);
}

.notification-icon {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--el-color-primary-light-8);
  color: var(--el-color-primary);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.notification-content {
  flex: 1;
  min-width: 0;
}

.notification-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.notification-desc {
  font-size: 13px;
  color: var(--el-text-color-regular);
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.notification-time {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.no-notifications {
  padding: 32px 16px;
  text-align: center;
  color: var(--el-text-color-placeholder);
  font-size: 14px;
}

.notification-footer {
  padding: 8px 16px;
  border-top: 1px solid var(--el-border-color-lighter);
  text-align: center;
}

/* 响应式 */
@media (max-width: 768px) {
  .title {
    display: none;
  }
  
  .username {
    display: none;
  }
  
  .notification-panel {
    width: 280px;
  }
}
</style>
