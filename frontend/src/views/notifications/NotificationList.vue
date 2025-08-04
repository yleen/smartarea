// 通知中心页面
<template>
  <div class="notification-list-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <h1 class="page-title">通知中心</h1>
        <el-badge :value="statistics.unread" :hidden="statistics.unread === 0">
          <el-icon size="24"><Message /></el-icon>
        </el-badge>
      </div>
      <div class="header-right">
        <el-button @click="markAllAsRead" :disabled="statistics.unread === 0">
          全部标记为已读
        </el-button>
        <el-button @click="clearAll" type="danger" plain>
          清空通知
        </el-button>
      </div>
    </div>

    <!-- 统计信息 -->
    <div class="statistics-bar">
      <el-row :gutter="16">
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ statistics.total }}</div>
            <div class="stat-label">全部通知</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number unread">{{ statistics.unread }}</div>
            <div class="stat-label">未读通知</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ statistics.system }}</div>
            <div class="stat-label">系统通知</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ statistics.workOrder }}</div>
            <div class="stat-label">工单通知</div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 筛选和搜索 -->
    <el-card class="filter-card">
      <el-form :model="filters" inline class="filter-form">
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="全部状态" clearable>
            <el-option label="未读" value="unread" />
            <el-option label="已读" value="read" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="类型">
          <el-select v-model="filters.type" placeholder="全部类型" clearable>
            <el-option label="系统通知" value="system" />
            <el-option label="工单通知" value="work_order" />
            <el-option label="公告通知" value="announcement" />
            <el-option label="聊天消息" value="chat" />
          </el-select>
        </el-form-item>

        <el-form-item label="时间范围">
          <el-date-picker
            v-model="filters.dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>

        <el-form-item label="搜索">
          <el-input
            v-model="filters.keyword"
            placeholder="搜索通知内容"
            :prefix-icon="Search"
            clearable
            style="width: 200px"
            @keyup.enter="loadNotifications"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="loadNotifications" :loading="loading">
            搜索
          </el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 通知列表 -->
    <el-card class="list-card">
      <div v-loading="loading" class="notification-list">
        <div
          v-for="notification in notifications"
          :key="notification.id"
          :class="['notification-item', { 'unread': !notification.is_read }]"
          @click="handleNotificationClick(notification)"
        >
          <div class="notification-icon">
            <el-icon :size="24" :color="getTypeColor(notification.type)">
              <component :is="getTypeIcon(notification.type)" />
            </el-icon>
          </div>
          
          <div class="notification-content">
            <div class="notification-header">
              <h4 class="notification-title">{{ notification.title }}</h4>
              <div class="notification-meta">
                <el-tag :type="getTypeTag(notification.type)" size="small">
                  {{ getTypeName(notification.type) }}
                </el-tag>
                <span class="notification-time">{{ formatTime(notification.created_at) }}</span>
              </div>
            </div>
            
            <div class="notification-body">
              <p class="notification-text">{{ notification.content }}</p>
              <div v-if="notification.extra_data" class="notification-extra">
                <!-- 工单相关信息 -->
                <div v-if="notification.type === 'work_order'" class="work-order-info">
                  <el-link 
                    type="primary" 
                    @click.stop="goToWorkOrder(notification.extra_data.work_order_id)"
                  >
                    查看工单 #{{ notification.extra_data.work_order_id }}
                  </el-link>
                </div>
                
                <!-- 公告相关信息 -->
                <div v-if="notification.type === 'announcement'" class="announcement-info">
                  <el-link 
                    type="primary" 
                    @click.stop="goToAnnouncement(notification.extra_data.announcement_id)"
                  >
                    查看公告
                  </el-link>
                </div>
                
                <!-- 聊天相关信息 -->
                <div v-if="notification.type === 'chat'" class="chat-info">
                  <el-link 
                    type="primary" 
                    @click.stop="goToChat(notification.extra_data.chat_id)"
                  >
                    查看聊天
                  </el-link>
                </div>
              </div>
            </div>
          </div>
          
          <div class="notification-actions">
            <el-button 
              v-if="!notification.is_read"
              type="primary"
              size="small"
              text
              @click.stop="markAsRead(notification)"
            >
              标记已读
            </el-button>
            <el-button 
              type="danger"
              size="small"
              text
              @click.stop="deleteNotification(notification)"
            >
              删除
            </el-button>
          </div>
        </div>

        <!-- 空状态 -->
        <div v-if="notifications.length === 0 && !loading" class="empty-state">
          <el-empty description="暂无通知">
            <el-button type="primary" @click="loadNotifications">
              刷新
            </el-button>
          </el-empty>
        </div>
      </div>

      <!-- 分页 -->
      <div v-if="notifications.length > 0" class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadNotifications"
          @current-change="loadNotifications"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { 
  Message, 
  Search,
  Bell,
  Document,
  ChatDotSquare,
  Setting,
  Warning
} from '@element-plus/icons-vue'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'
import type { Notification } from '@/types/notification'

const router = useRouter()

// 加载状态
const loading = ref(false)

// 统计数据
const statistics = ref({
  total: 25,
  unread: 8,
  system: 12,
  workOrder: 13
})

// 筛选条件
const filters = reactive({
  status: '',
  type: '',
  dateRange: [] as string[],
  keyword: ''
})

// 分页信息
const pagination = reactive({
  page: 1,
  size: 20,
  total: 0
})

// 通知列表
const notifications = ref<Notification[]>([])

// 获取类型图标
const getTypeIcon = (type: string) => {
  const iconMap: Record<string, any> = {
    system: Setting,
    work_order: Document,
    announcement: Bell,
    chat: ChatDotSquare
  }
  return iconMap[type] || Bell
}

// 获取类型颜色
const getTypeColor = (type: string) => {
  const colorMap: Record<string, string> = {
    system: '#409EFF',
    work_order: '#E6A23C',
    announcement: '#67C23A',
    chat: '#F56C6C'
  }
  return colorMap[type] || '#909399'
}

// 获取类型标签
const getTypeTag = (type: string) => {
  const tagMap: Record<string, string> = {
    system: 'primary',
    work_order: 'warning',
    announcement: 'success',
    chat: 'danger'
  }
  return tagMap[type] || ''
}

// 获取类型名称
const getTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    system: '系统通知',
    work_order: '工单通知',
    announcement: '公告通知',
    chat: '聊天消息'
  }
  return nameMap[type] || type
}

// 格式化时间
const formatTime = (time: string) => {
  const now = new Date()
  const notificationTime = new Date(time)
  const diffMs = now.getTime() - notificationTime.getTime()
  const diffMins = Math.floor(diffMs / (1000 * 60))
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffMins < 1) {
    return '刚刚'
  } else if (diffMins < 60) {
    return `${diffMins}分钟前`
  } else if (diffHours < 24) {
    return `${diffHours}小时前`
  } else if (diffDays < 7) {
    return `${diffDays}天前`
  } else {
    return formatDate(time, 'MM-DD HH:mm')
  }
}

// 加载通知列表
const loadNotifications = async () => {
  try {
    loading.value = true
    
    // TODO: 调用API获取通知列表
    // 模拟数据
    const mockData = [
      {
        id: 1,
        title: '工单已分配',
        content: '您提交的工单"卫生间水龙头漏水"已分配给维修师傅处理',
        type: 'work_order',
        is_read: false,
        extra_data: { work_order_id: 1 },
        created_at: '2024-01-15T14:30:00Z'
      },
      {
        id: 2,
        title: '新公告发布',
        content: '物业发布了新的公告"春节放假通知"，请及时查看',
        type: 'announcement',
        is_read: false,
        extra_data: { announcement_id: 1 },
        created_at: '2024-01-15T10:00:00Z'
      },
      {
        id: 3,
        title: '系统维护通知',
        content: '系统将于今晚22:00-24:00进行维护升级，期间可能影响正常使用',
        type: 'system',
        is_read: true,
        extra_data: null,
        created_at: '2024-01-14T16:00:00Z'
      },
      {
        id: 4,
        title: '新消息',
        content: '维修师傅在工单中回复了您',
        type: 'chat',
        is_read: false,
        extra_data: { chat_id: 2 },
        created_at: '2024-01-14T11:30:00Z'
      },
      {
        id: 5,
        title: '工单状态更新',
        content: '您的工单"邻居噪音投诉"状态已更新为"处理中"',
        type: 'work_order',
        is_read: true,
        extra_data: { work_order_id: 2 },
        created_at: '2024-01-13T20:15:00Z'
      }
    ]
    
    notifications.value = mockData
    pagination.total = mockData.length
    
    // 更新统计数据
    statistics.value.unread = mockData.filter(n => !n.is_read).length
    
  } catch (error: any) {
    console.error('加载通知列表失败:', error)
    showMessage.error(error.message || '加载通知列表失败')
  } finally {
    loading.value = false
  }
}

// 重置筛选条件
const resetFilters = () => {
  Object.keys(filters).forEach(key => {
    if (key === 'dateRange') {
      filters[key] = []
    } else {
      filters[key] = ''
    }
  })
  loadNotifications()
}

// 处理通知点击
const handleNotificationClick = (notification: Notification) => {
  // 标记为已读
  if (!notification.is_read) {
    markAsRead(notification)
  }
  
  // 根据类型跳转
  if (notification.extra_data) {
    switch (notification.type) {
      case 'work_order':
        goToWorkOrder(notification.extra_data.work_order_id)
        break
      case 'announcement':
        goToAnnouncement(notification.extra_data.announcement_id)
        break
      case 'chat':
        goToChat(notification.extra_data.chat_id)
        break
    }
  }
}

// 标记为已读
const markAsRead = async (notification: Notification) => {
  try {
    // TODO: 调用API标记为已读
    notification.is_read = true
    statistics.value.unread = Math.max(0, statistics.value.unread - 1)
    showMessage.success('已标记为已读')
  } catch (error: any) {
    console.error('标记已读失败:', error)
    showMessage.error('操作失败')
  }
}

// 全部标记为已读
const markAllAsRead = async () => {
  try {
    // TODO: 调用API全部标记为已读
    notifications.value.forEach(n => n.is_read = true)
    statistics.value.unread = 0
    showMessage.success('已全部标记为已读')
  } catch (error: any) {
    console.error('全部标记已读失败:', error)
    showMessage.error('操作失败')
  }
}

// 删除通知
const deleteNotification = async (notification: Notification) => {
  try {
    await ElMessageBox.confirm('确定要删除这条通知吗？', '删除通知', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // TODO: 调用API删除通知
    const index = notifications.value.findIndex(n => n.id === notification.id)
    if (index > -1) {
      notifications.value.splice(index, 1)
      statistics.value.total--
      if (!notification.is_read) {
        statistics.value.unread--
      }
    }
    
    showMessage.success('通知已删除')
    
  } catch (error) {
    // 用户取消
  }
}

// 清空所有通知
const clearAll = async () => {
  try {
    await ElMessageBox.confirm('确定要清空所有通知吗？', '清空通知', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // TODO: 调用API清空通知
    notifications.value = []
    statistics.value.total = 0
    statistics.value.unread = 0
    
    showMessage.success('通知已清空')
    
  } catch (error) {
    // 用户取消
  }
}

// 跳转到工单
const goToWorkOrder = (workOrderId: number) => {
  router.push(`/work-orders/${workOrderId}`)
}

// 跳转到公告
const goToAnnouncement = (announcementId: number) => {
  router.push(`/announcements/${announcementId}`)
}

// 跳转到聊天
const goToChat = (chatId: number) => {
  router.push(`/chat/${chatId}`)
}

onMounted(() => {
  loadNotifications()
})
</script>

<style scoped>
.notification-list-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.header-right {
  display: flex;
  gap: 12px;
}

.statistics-bar {
  margin-bottom: 24px;
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.stat-item {
  text-align: center;
  padding: 16px;
  border-radius: 8px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  transition: transform 0.3s;
}

.stat-item:hover {
  transform: translateY(-2px);
}

.stat-number {
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
  margin-bottom: 8px;
}

.stat-number.unread {
  color: #ff6b6b;
}

.stat-label {
  font-size: 14px;
  opacity: 0.9;
}

.filter-card {
  margin-bottom: 24px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.list-card {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.notification-list {
  min-height: 400px;
}

.notification-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  cursor: pointer;
  transition: all 0.3s;
  position: relative;
}

.notification-item:hover {
  background: var(--el-fill-color-light);
}

.notification-item.unread {
  background: var(--el-color-primary-light-9);
  border-left: 4px solid var(--el-color-primary);
}

.notification-item.unread::before {
  content: '';
  position: absolute;
  top: 20px;
  right: 20px;
  width: 8px;
  height: 8px;
  background: var(--el-color-danger);
  border-radius: 50%;
}

.notification-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  background: var(--el-fill-color-lighter);
  border-radius: 50%;
}

.notification-content {
  flex: 1;
  min-width: 0;
}

.notification-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
}

.notification-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
  line-height: 1.4;
}

.notification-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.notification-time {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.notification-body {
  margin-bottom: 8px;
}

.notification-text {
  color: var(--el-text-color-regular);
  line-height: 1.6;
  margin: 0 0 8px 0;
}

.notification-extra {
  margin-top: 8px;
}

.notification-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
  align-items: flex-end;
}

.empty-state {
  padding: 60px 20px;
  text-align: center;
}

.pagination-wrapper {
  display: flex;
  justify-content: center;
  margin-top: 24px;
  padding-top: 24px;
  border-top: 1px solid var(--el-border-color-lighter);
}

/* 响应式 */
@media (max-width: 768px) {
  .notification-list-page {
    padding: 16px;
  }
  
  .page-header {
    flex-direction: column;
    gap: 16px;
    align-items: stretch;
  }
  
  .header-right {
    justify-content: flex-end;
  }
  
  .statistics-bar .el-row {
    --el-row-gutter: 8px;
  }
  
  .stat-item {
    padding: 12px 8px;
  }
  
  .stat-number {
    font-size: 20px;
  }
  
  .filter-form {
    flex-direction: column;
  }
  
  .notification-item {
    flex-direction: column;
    gap: 12px;
    padding: 16px;
  }
  
  .notification-header {
    flex-direction: column;
    gap: 8px;
    align-items: flex-start;
  }
  
  .notification-meta {
    align-self: flex-start;
  }
  
  .notification-actions {
    flex-direction: row;
    align-items: center;
    justify-content: flex-start;
  }
}
</style>
