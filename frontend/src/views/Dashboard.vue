// 仪表板页面
<template>
  <div class="dashboard-page">
    <!-- 页面标题 -->
    <div class="page-header">
      <h1 class="page-title">欢迎回来，{{ userStore.userInfo?.real_name || userStore.userInfo?.username }}</h1>
      <p class="page-subtitle">今天是 {{ currentDate }}，祝您工作愉快！</p>
    </div>

    <!-- 数据统计卡片 -->
    <div class="stats-grid">
      <el-row :gutter="24">
        <el-col :xs="24" :sm="12" :lg="6">
          <div class="stat-card">
            <div class="stat-icon" style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%)">
              <el-icon size="24"><Document /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ dashboardData.workOrderStats.total }}</div>
              <div class="stat-label">工单总数</div>
              <div class="stat-change positive">
                <el-icon><TrendCharts /></el-icon>
                +{{ dashboardData.workOrderStats.todayNew }} 今日新增
              </div>
            </div>
          </div>
        </el-col>

        <el-col :xs="24" :sm="12" :lg="6">
          <div class="stat-card">
            <div class="stat-icon" style="background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%)">
              <el-icon size="24"><Clock /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ dashboardData.workOrderStats.pending }}</div>
              <div class="stat-label">待处理工单</div>
              <div class="stat-change" :class="dashboardData.workOrderStats.pending > 10 ? 'negative' : 'neutral'">
                <el-icon><Warning /></el-icon>
                需要及时处理
              </div>
            </div>
          </div>
        </el-col>

        <el-col :xs="24" :sm="12" :lg="6">
          <div class="stat-card">
            <div class="stat-icon" style="background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)">
              <el-icon size="24"><Bell /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ dashboardData.announcementStats.published }}</div>
              <div class="stat-label">已发布公告</div>
              <div class="stat-change positive">
                <el-icon><View /></el-icon>
                {{ dashboardData.announcementStats.totalViews }} 总浏览量
              </div>
            </div>
          </div>
        </el-col>

        <el-col :xs="24" :sm="12" :lg="6">
          <div class="stat-card">
            <div class="stat-icon" style="background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)">
              <el-icon size="24"><ChatDotRound /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ dashboardData.messageStats.unread }}</div>
              <div class="stat-label">未读消息</div>
              <div class="stat-change positive">
                <el-icon><Message /></el-icon>
                {{ dashboardData.messageStats.todayCount }} 今日消息
              </div>
            </div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 主要内容区域 -->
    <div class="main-content">
      <el-row :gutter="24">
        <!-- 左侧内容 -->
        <el-col :xs="24" :lg="16">
          <!-- 最近工单 -->
          <div class="content-card">
            <div class="card-header">
              <h3>最近工单</h3>
              <el-button type="primary" text @click="goToWorkOrders">查看全部</el-button>
            </div>
            <div class="card-content">
              <el-table :data="recentWorkOrders" style="width: 100%" max-height="300">
                <el-table-column prop="id" label="工单号" width="100" />
                <el-table-column prop="title" label="标题" show-overflow-tooltip />
                <el-table-column prop="type" label="类型" width="100">
                  <template #default="{ row }">
                    <el-tag :type="getWorkOrderTypeTag(row.type)">{{ getWorkOrderTypeName(row.type) }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="status" label="状态" width="100">
                  <template #default="{ row }">
                    <el-tag :type="getWorkOrderStatusTag(row.status)">{{ getWorkOrderStatusName(row.status) }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="created_at" label="创建时间" width="120">
                  <template #default="{ row }">
                    {{ formatDate(row.created_at) }}
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="80">
                  <template #default="{ row }">
                    <el-button type="primary" text size="small" @click="viewWorkOrder(row.id)">
                      查看
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </div>

          <!-- 工单统计图表 -->
          <div class="content-card" style="margin-top: 24px;">
            <div class="card-header">
              <h3>工单统计趋势</h3>
              <el-radio-group v-model="chartPeriod" size="small">
                <el-radio-button label="week">最近7天</el-radio-button>
                <el-radio-button label="month">最近30天</el-radio-button>
              </el-radio-group>
            </div>
            <div class="card-content">
              <div class="chart-container" ref="chartRef" style="height: 300px;">
                <!-- 这里可以集成 ECharts 或其他图表库 -->
                <div class="chart-placeholder">
                  <el-icon size="48" color="#ddd"><TrendCharts /></el-icon>
                  <p>工单趋势图表</p>
                </div>
              </div>
            </div>
          </div>
        </el-col>

        <!-- 右侧内容 -->
        <el-col :xs="24" :lg="8">
          <!-- 快速操作 -->
          <div class="content-card">
            <div class="card-header">
              <h3>快速操作</h3>
            </div>
            <div class="card-content">
              <div class="quick-actions">
                <el-button 
                  type="primary" 
                  :icon="Plus" 
                  class="action-btn"
                  @click="createWorkOrder"
                >
                  创建工单
                </el-button>
                <el-button 
                  type="success" 
                  :icon="Bell" 
                  class="action-btn"
                  @click="createAnnouncement"
                  v-if="hasPermission(['admin', 'staff'])"
                >
                  发布公告
                </el-button>
                <el-button 
                  type="info" 
                  :icon="ChatDotRound" 
                  class="action-btn"
                  @click="goToChat"
                >
                  进入聊天
                </el-button>
                <el-button 
                  type="warning" 
                  :icon="DataAnalysis" 
                  class="action-btn"
                  @click="goToStatistics"
                  v-if="hasPermission(['admin', 'staff'])"
                >
                  数据统计
                </el-button>
              </div>
            </div>
          </div>

          <!-- 最新公告 -->
          <div class="content-card" style="margin-top: 24px;">
            <div class="card-header">
              <h3>最新公告</h3>
              <el-button type="primary" text @click="goToAnnouncements">查看全部</el-button>
            </div>
            <div class="card-content">
              <div class="announcement-list">
                <div 
                  v-for="announcement in recentAnnouncements" 
                  :key="announcement.id"
                  class="announcement-item"
                  @click="viewAnnouncement(announcement.id)"
                >
                  <div class="announcement-icon">
                    <el-icon :color="getAnnouncementColor(announcement.type)">
                      <Bell v-if="announcement.type === 'notice'" />
                      <Warning v-else-if="announcement.type === 'urgent'" />
                      <Star v-else-if="announcement.type === 'activity'" />
                      <Tools v-else />
                    </el-icon>
                  </div>
                  <div class="announcement-content">
                    <div class="announcement-title">{{ announcement.title }}</div>
                    <div class="announcement-time">{{ formatTime(announcement.created_at) }}</div>
                  </div>
                  <div class="announcement-badge" v-if="announcement.is_pinned">
                    <el-icon color="#f56c6c"><Flag /></el-icon>
                  </div>
                </div>
                <div v-if="recentAnnouncements.length === 0" class="no-data">
                  暂无公告
                </div>
              </div>
            </div>
          </div>

          <!-- 在线用户 -->
          <div class="content-card" style="margin-top: 24px;">
            <div class="card-header">
              <h3>在线用户</h3>
              <span class="online-count">{{ onlineUsers.length }} 人在线</span>
            </div>
            <div class="card-content">
              <div class="online-users-list">
                <div 
                  v-for="user in onlineUsers.slice(0, 8)" 
                  :key="user.user_id"
                  class="online-user-item"
                >
                  <el-avatar :size="32" :src="user.avatar">
                    {{ user.username.charAt(0).toUpperCase() }}
                  </el-avatar>
                  <div class="user-info">
                    <div class="user-name">{{ user.username }}</div>
                    <div class="user-status" :class="user.status">{{ getStatusText(user.status) }}</div>
                  </div>
                </div>
                <div v-if="onlineUsers.length === 0" class="no-data">
                  暂无在线用户
                </div>
              </div>
            </div>
          </div>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  Document,
  Clock,
  Bell,
  ChatDotRound,
  TrendCharts,
  Warning,
  View,
  Message,
  Plus,
  DataAnalysis,
  Star,
  Tools,
  Flag
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { formatDate, formatRelativeTime } from '@/utils/date'
import type { WorkOrder } from '@/types/workOrder'
import type { Announcement } from '@/types/announcement'
import type { OnlineUser } from '@/types/chat'

const router = useRouter()
const userStore = useUserStore()

// 当前日期
const currentDate = computed(() => {
  return new Date().toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long'
  })
})

// 图表周期
const chartPeriod = ref('week')

// 图表容器引用
const chartRef = ref()

// 仪表板数据
const dashboardData = reactive({
  workOrderStats: {
    total: 0,
    pending: 0,
    todayNew: 0
  },
  announcementStats: {
    published: 0,
    totalViews: 0
  },
  messageStats: {
    unread: 0,
    todayCount: 0
  }
})

// 最近工单
const recentWorkOrders = ref<WorkOrder[]>([])

// 最新公告
const recentAnnouncements = ref<Announcement[]>([])

// 在线用户
const onlineUsers = ref<OnlineUser[]>([])

// 权限检查
const hasPermission = (roles: string[]) => {
  const userRole = userStore.userInfo?.role
  return userRole && roles.includes(userRole)
}

// 获取工单类型标签
const getWorkOrderTypeTag = (type: string) => {
  const tagMap: Record<string, string> = {
    maintenance: 'warning',
    repair: 'danger',
    complaint: 'info',
    suggestion: 'success',
    other: ''
  }
  return tagMap[type] || ''
}

// 获取工单类型名称
const getWorkOrderTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    maintenance: '维修',
    repair: '报修',
    complaint: '投诉',
    suggestion: '建议',
    other: '其他'
  }
  return nameMap[type] || type
}

// 获取工单状态标签
const getWorkOrderStatusTag = (status: string) => {
  const tagMap: Record<string, string> = {
    pending: 'info',
    processing: 'warning',
    completed: 'success',
    closed: '',
    cancelled: 'danger'
  }
  return tagMap[status] || ''
}

// 获取工单状态名称
const getWorkOrderStatusName = (status: string) => {
  const nameMap: Record<string, string> = {
    pending: '待处理',
    processing: '处理中',
    completed: '已完成',
    closed: '已关闭',
    cancelled: '已取消'
  }
  return nameMap[status] || status
}

// 获取公告颜色
const getAnnouncementColor = (type: string) => {
  const colorMap: Record<string, string> = {
    notice: '#409EFF',
    urgent: '#F56C6C',
    activity: '#67C23A',
    maintenance: '#E6A23C'
  }
  return colorMap[type] || '#909399'
}

// 获取用户状态文本
const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    online: '在线',
    offline: '离线',
    away: '离开',
    busy: '忙碌'
  }
  return statusMap[status] || status
}

// 格式化时间
const formatTime = (time: string) => {
  return formatRelativeTime(time)
}

// 查看工单
const viewWorkOrder = (id: number) => {
  router.push(`/work-orders/${id}`)
}

// 查看公告
const viewAnnouncement = (id: number) => {
  router.push(`/announcements/${id}`)
}

// 快速操作
const createWorkOrder = () => {
  router.push('/work-orders/create')
}

const createAnnouncement = () => {
  router.push('/announcements/create')
}

const goToChat = () => {
  router.push('/chat')
}

const goToStatistics = () => {
  router.push('/statistics')
}

const goToWorkOrders = () => {
  router.push('/work-orders')
}

const goToAnnouncements = () => {
  router.push('/announcements')
}

// 加载仪表板数据
const loadDashboardData = async () => {
  try {
    // TODO: 调用API获取仪表板数据
    // 模拟数据
    dashboardData.workOrderStats = {
      total: 156,
      pending: 23,
      todayNew: 8
    }
    
    dashboardData.announcementStats = {
      published: 45,
      totalViews: 1234
    }
    
    dashboardData.messageStats = {
      unread: 5,
      todayCount: 12
    }
    
    // 加载最近工单
    recentWorkOrders.value = [
      {
        id: 1,
        title: '电梯故障报修',
        type: 'repair',
        status: 'pending',
        created_at: '2024-01-15T10:30:00Z'
      },
      {
        id: 2,
        title: '空调维修申请',
        type: 'maintenance',
        status: 'processing',
        created_at: '2024-01-15T09:15:00Z'
      }
    ] as WorkOrder[]
    
    // 加载最新公告
    recentAnnouncements.value = [
      {
        id: 1,
        title: '春节放假通知',
        type: 'notice',
        is_pinned: true,
        created_at: '2024-01-15T08:00:00Z'
      },
      {
        id: 2,
        title: '紧急停水通知',
        type: 'urgent',
        is_pinned: false,
        created_at: '2024-01-14T16:30:00Z'
      }
    ] as Announcement[]
    
    // 加载在线用户
    onlineUsers.value = [
      {
        user_id: 1,
        username: '张三',
        avatar: '',
        status: 'online',
        last_seen: new Date().toISOString()
      },
      {
        user_id: 2,
        username: '李四',
        avatar: '',
        status: 'away',
        last_seen: new Date().toISOString()
      }
    ]
    
  } catch (error) {
    console.error('加载仪表板数据失败:', error)
  }
}

onMounted(() => {
  loadDashboardData()
})
</script>

<style scoped>
.dashboard-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.page-header {
  margin-bottom: 32px;
}

.page-title {
  font-size: 28px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0 0 8px 0;
}

.page-subtitle {
  font-size: 16px;
  color: var(--el-text-color-regular);
  margin: 0;
}

.stats-grid {
  margin-bottom: 32px;
}

.stat-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.05);
  display: flex;
  align-items: center;
  gap: 16px;
  transition: all 0.3s ease;
  height: 120px;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  flex-shrink: 0;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
  color: var(--el-text-color-primary);
  line-height: 1;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: var(--el-text-color-regular);
  margin-bottom: 8px;
}

.stat-change {
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.stat-change.positive {
  color: #67C23A;
}

.stat-change.negative {
  color: #F56C6C;
}

.stat-change.neutral {
  color: #E6A23C;
}

.content-card {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  overflow: hidden;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.card-header h3 {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.card-content {
  padding: 20px 24px;
}

.quick-actions {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 12px;
}

.action-btn {
  width: 100%;
  height: 48px;
  border-radius: 8px;
  font-weight: 500;
}

.announcement-list {
  max-height: 300px;
  overflow-y: auto;
}

.announcement-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
  cursor: pointer;
  transition: background 0.2s ease;
}

.announcement-item:last-child {
  border-bottom: none;
}

.announcement-item:hover {
  background: var(--el-fill-color-lighter);
  border-radius: 4px;
  margin: 0 -8px;
  padding: 12px 8px;
}

.announcement-icon {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--el-fill-color-light);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.announcement-content {
  flex: 1;
  min-width: 0;
}

.announcement-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.announcement-time {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.announcement-badge {
  flex-shrink: 0;
}

.online-count {
  font-size: 12px;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);
  padding: 4px 8px;
  border-radius: 4px;
}

.online-users-list {
  max-height: 240px;
  overflow-y: auto;
}

.online-user-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  margin-bottom: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-status {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.user-status.online {
  color: #67C23A;
}

.user-status.away {
  color: #E6A23C;
}

.user-status.busy {
  color: #F56C6C;
}

.chart-container {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.chart-placeholder {
  text-align: center;
  color: var(--el-text-color-placeholder);
}

.chart-placeholder p {
  margin: 8px 0 0 0;
  font-size: 14px;
}

.no-data {
  text-align: center;
  color: var(--el-text-color-placeholder);
  padding: 32px 0;
  font-size: 14px;
}

/* 响应式 */
@media (max-width: 768px) {
  .dashboard-page {
    padding: 16px;
  }
  
  .page-title {
    font-size: 24px;
  }
  
  .stat-card {
    padding: 16px;
    height: 100px;
  }
  
  .stat-value {
    font-size: 24px;
  }
  
  .card-content {
    padding: 16px;
  }
  
  .quick-actions {
    grid-template-columns: 1fr;
  }
}
</style>
