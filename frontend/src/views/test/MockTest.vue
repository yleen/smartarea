<!-- Mock数据测试页面 -->
<template>
  <div class="mock-test-page">
    <el-card class="header-card">
      <template #header>
        <div class="card-header">
          <h1>Mock数据测试页面</h1>
          <el-button type="primary" @click="runAllTests">运行所有测试</el-button>
        </div>
      </template>
      <el-alert 
        title="测试说明" 
        type="info" 
        :closable="false"
        description="此页面用于测试前端Mock数据是否正常工作。点击各个测试按钮可以验证不同API接口的响应。"
      />
    </el-card>

    <!-- 认证测试 -->
    <el-card class="test-section">
      <template #header>
        <h2>用户认证测试</h2>
      </template>
      <div class="test-buttons">
        <el-button @click="testLogin" :loading="loginLoading">测试登录</el-button>
        <el-button @click="testGetUserInfo" :loading="userInfoLoading">获取用户信息</el-button>
        <el-button @click="testLogout" :loading="logoutLoading">测试退出</el-button>
      </div>
      <div v-if="authResults.length" class="test-results">
        <h3>测试结果：</h3>
        <div v-for="result in authResults" :key="result.id" class="result-item">
          <el-tag :type="result.success ? 'success' : 'danger'">
            {{ result.api }}
          </el-tag>
          <span class="result-message">{{ result.message }}</span>
          <el-button type="text" @click="showDetails(result)">查看详情</el-button>
        </div>
      </div>
    </el-card>

    <!-- 公告测试 -->
    <el-card class="test-section">
      <template #header>
        <h2>公告管理测试</h2>
      </template>
      <div class="test-buttons">
        <el-button @click="testGetAnnouncements" :loading="announcementsLoading">获取公告列表</el-button>
        <el-button @click="testGetAnnouncementDetail" :loading="announcementDetailLoading">获取公告详情</el-button>
        <el-button @click="testCreateAnnouncement" :loading="createAnnouncementLoading">创建公告</el-button>
      </div>
      <div v-if="announcementResults.length" class="test-results">
        <h3>测试结果：</h3>
        <div v-for="result in announcementResults" :key="result.id" class="result-item">
          <el-tag :type="result.success ? 'success' : 'danger'">
            {{ result.api }}
          </el-tag>
          <span class="result-message">{{ result.message }}</span>
          <el-button type="text" @click="showDetails(result)">查看详情</el-button>
        </div>
      </div>
    </el-card>

    <!-- 工单测试 -->
    <el-card class="test-section">
      <template #header>
        <h2>工单管理测试</h2>
      </template>
      <div class="test-buttons">
        <el-button @click="testGetWorkOrders" :loading="workOrdersLoading">获取工单列表</el-button>
        <el-button @click="testGetWorkOrderDetail" :loading="workOrderDetailLoading">获取工单详情</el-button>
        <el-button @click="testCreateWorkOrder" :loading="createWorkOrderLoading">创建工单</el-button>
      </div>
      <div v-if="workOrderResults.length" class="test-results">
        <h3>测试结果：</h3>
        <div v-for="result in workOrderResults" :key="result.id" class="result-item">
          <el-tag :type="result.success ? 'success' : 'danger'">
            {{ result.api }}
          </el-tag>
          <span class="result-message">{{ result.message }}</span>
          <el-button type="text" @click="showDetails(result)">查看详情</el-button>
        </div>
      </div>
    </el-card>

    <!-- 通知测试 -->
    <el-card class="test-section">
      <template #header>
        <h2>通知系统测试</h2>
      </template>
      <div class="test-buttons">
        <el-button @click="testGetNotifications" :loading="notificationsLoading">获取通知列表</el-button>
        <el-button @click="testGetUnreadCount" :loading="unreadCountLoading">获取未读数量</el-button>
      </div>
      <div v-if="notificationResults.length" class="test-results">
        <h3>测试结果：</h3>
        <div v-for="result in notificationResults" :key="result.id" class="result-item">
          <el-tag :type="result.success ? 'success' : 'danger'">
            {{ result.api }}
          </el-tag>
          <span class="result-message">{{ result.message }}</span>
          <el-button type="text" @click="showDetails(result)">查看详情</el-button>
        </div>
      </div>
    </el-card>

    <!-- 聊天测试 -->
    <el-card class="test-section">
      <template #header>
        <h2>聊天系统测试</h2>
      </template>
      <div class="test-buttons">
        <el-button @click="testGetChatUsers" :loading="chatUsersLoading">获取聊天用户</el-button>
        <el-button @click="testGetChatMessages" :loading="chatMessagesLoading">获取聊天消息</el-button>
      </div>
      <div v-if="chatResults.length" class="test-results">
        <h3>测试结果：</h3>
        <div v-for="result in chatResults" :key="result.id" class="result-item">
          <el-tag :type="result.success ? 'success' : 'danger'">
            {{ result.api }}
          </el-tag>
          <span class="result-message">{{ result.message }}</span>
          <el-button type="text" @click="showDetails(result)">查看详情</el-button>
        </div>
      </div>
    </el-card>

    <!-- 统计数据测试 -->
    <el-card class="test-section">
      <template #header>
        <h2>统计数据测试</h2>
      </template>
      <div class="test-buttons">
        <el-button @click="testGetDashboardStats" :loading="dashboardStatsLoading">获取仪表板统计</el-button>
        <el-button @click="testGetCommunities" :loading="communitiesLoading">获取社区列表</el-button>
      </div>
      <div v-if="statisticsResults.length" class="test-results">
        <h3>测试结果：</h3>
        <div v-for="result in statisticsResults" :key="result.id" class="result-item">
          <el-tag :type="result.success ? 'success' : 'danger'">
            {{ result.api }}
          </el-tag>
          <span class="result-message">{{ result.message }}</span>
          <el-button type="text" @click="showDetails(result)">查看详情</el-button>
        </div>
      </div>
    </el-card>

    <!-- 详情对话框 -->
    <el-dialog v-model="detailVisible" title="API响应详情" width="60%">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="API名称">
          {{ currentDetail?.api }}
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="currentDetail?.success ? 'success' : 'danger'">
            {{ currentDetail?.success ? '成功' : '失败' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="消息">
          {{ currentDetail?.message }}
        </el-descriptions-item>
        <el-descriptions-item label="响应时间">
          {{ currentDetail?.duration }}ms
        </el-descriptions-item>
      </el-descriptions>
      <div class="response-data">
        <h4>响应数据：</h4>
        <el-input
          v-model="responseJson"
          type="textarea"
          :rows="15"
          readonly
          class="json-viewer"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { showMessage } from '@/utils/message'

// API导入
import { login, getUserInfo, logout } from '@/api/auth'
import { getAnnouncements, getAnnouncementDetail, createAnnouncement } from '@/api/announcements'
import { getWorkOrders, getWorkOrderDetail, createWorkOrder } from '@/api/workOrders'
import { getNotifications, getUnreadCount } from '@/api/notifications'
import { getChatUsers, getChatMessages } from '@/api/chat'
import { getDashboardStats } from '@/api/statistics'
import { getCommunities } from '@/api/communities'

// 加载状态
const loginLoading = ref(false)
const userInfoLoading = ref(false)
const logoutLoading = ref(false)
const announcementsLoading = ref(false)
const announcementDetailLoading = ref(false)
const createAnnouncementLoading = ref(false)
const workOrdersLoading = ref(false)
const workOrderDetailLoading = ref(false)
const createWorkOrderLoading = ref(false)
const notificationsLoading = ref(false)
const unreadCountLoading = ref(false)
const chatUsersLoading = ref(false)
const chatMessagesLoading = ref(false)
const dashboardStatsLoading = ref(false)
const communitiesLoading = ref(false)

// 测试结果
interface TestResult {
  id: string
  api: string
  success: boolean
  message: string
  data?: any
  duration: number
}

const authResults = ref<TestResult[]>([])
const announcementResults = ref<TestResult[]>([])
const workOrderResults = ref<TestResult[]>([])
const notificationResults = ref<TestResult[]>([])
const chatResults = ref<TestResult[]>([])
const statisticsResults = ref<TestResult[]>([])

// 详情对话框
const detailVisible = ref(false)
const currentDetail = ref<TestResult | null>(null)

const responseJson = computed(() => {
  if (!currentDetail.value?.data) return ''
  return JSON.stringify(currentDetail.value.data, null, 2)
})

// 执行测试的通用方法
const executeTest = async (
  name: string,
  apiCall: () => Promise<any>,
  resultArray: any,
  loadingRef: any
) => {
  loadingRef.value = true
  const startTime = Date.now()
  
  try {
    const response = await apiCall()
    const duration = Date.now() - startTime
    
    const result: TestResult = {
      id: Date.now().toString(),
      api: name,
      success: true,
      message: '请求成功',
      data: response,
      duration
    }
    
    resultArray.value.unshift(result)
    showMessage.success(`${name} 测试成功`)
    
  } catch (error: any) {
    const duration = Date.now() - startTime
    
    const result: TestResult = {
      id: Date.now().toString(),
      api: name,
      success: false,
      message: error.message || '请求失败',
      data: error,
      duration
    }
    
    resultArray.value.unshift(result)
    showMessage.error(`${name} 测试失败: ${error.message}`)
  } finally {
    loadingRef.value = false
  }
}

// 认证测试
const testLogin = () => {
  executeTest(
    '用户登录',
    () => login({ username: 'admin', password: '123456' }),
    authResults,
    loginLoading
  )
}

const testGetUserInfo = () => {
  executeTest(
    '获取用户信息',
    () => getUserInfo(),
    authResults,
    userInfoLoading
  )
}

const testLogout = () => {
  executeTest(
    '用户退出',
    () => logout(),
    authResults,
    logoutLoading
  )
}

// 公告测试
const testGetAnnouncements = () => {
  executeTest(
    '获取公告列表',
    () => getAnnouncements({ page: 1, pageSize: 10 }),
    announcementResults,
    announcementsLoading
  )
}

const testGetAnnouncementDetail = () => {
  executeTest(
    '获取公告详情',
    () => getAnnouncementDetail(1),
    announcementResults,
    announcementDetailLoading
  )
}

const testCreateAnnouncement = () => {
  executeTest(
    '创建公告',
    () => createAnnouncement({
      title: '测试公告',
      content: '<p>这是一个测试公告</p>',
      type: 'notice',
      priority: 'medium',
      community_ids: [1],
      tags: ['测试']
    }),
    announcementResults,
    createAnnouncementLoading
  )
}

// 工单测试
const testGetWorkOrders = () => {
  executeTest(
    '获取工单列表',
    () => getWorkOrders({ page: 1, pageSize: 10 }),
    workOrderResults,
    workOrdersLoading
  )
}

const testGetWorkOrderDetail = () => {
  executeTest(
    '获取工单详情',
    () => getWorkOrderDetail(1),
    workOrderResults,
    workOrderDetailLoading
  )
}

const testCreateWorkOrder = () => {
  executeTest(
    '创建工单',
    () => createWorkOrder({
      title: '测试工单',
      description: '这是一个测试工单',
      category: 'maintenance',
      priority: 'medium',
      community_id: 1,
      building: '测试楼',
      unit: '测试单元',
      contact_phone: '13800138000'
    }),
    workOrderResults,
    createWorkOrderLoading
  )
}

// 通知测试
const testGetNotifications = () => {
  executeTest(
    '获取通知列表',
    () => getNotifications({ page: 1, pageSize: 10 }),
    notificationResults,
    notificationsLoading
  )
}

const testGetUnreadCount = () => {
  executeTest(
    '获取未读数量',
    () => getUnreadCount(),
    notificationResults,
    unreadCountLoading
  )
}

// 聊天测试
const testGetChatUsers = () => {
  executeTest(
    '获取聊天用户',
    () => getChatUsers(),
    chatResults,
    chatUsersLoading
  )
}

const testGetChatMessages = () => {
  executeTest(
    '获取聊天消息',
    () => getChatMessages(2),
    chatResults,
    chatMessagesLoading
  )
}

// 统计数据测试
const testGetDashboardStats = () => {
  executeTest(
    '获取仪表板统计',
    () => getDashboardStats(),
    statisticsResults,
    dashboardStatsLoading
  )
}

const testGetCommunities = () => {
  executeTest(
    '获取社区列表',
    () => getCommunities(),
    statisticsResults,
    communitiesLoading
  )
}

// 显示详情
const showDetails = (result: TestResult) => {
  currentDetail.value = result
  detailVisible.value = true
}

// 运行所有测试
const runAllTests = async () => {
  showMessage.info('开始运行所有测试...')
  
  // 认证测试
  await testLogin()
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetUserInfo()
  
  // 公告测试
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetAnnouncements()
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetAnnouncementDetail()
  
  // 工单测试
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetWorkOrders()
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetWorkOrderDetail()
  
  // 通知测试
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetNotifications()
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetUnreadCount()
  
  // 聊天测试
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetChatUsers()
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetChatMessages()
  
  // 统计数据测试
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetDashboardStats()
  await new Promise(resolve => setTimeout(resolve, 500))
  await testGetCommunities()
  
  showMessage.success('所有测试完成！')
}
</script>

<style scoped>
.mock-test-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.header-card {
  margin-bottom: 24px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header h1 {
  margin: 0;
  color: var(--el-text-color-primary);
}

.test-section {
  margin-bottom: 24px;
}

.test-section h2 {
  margin: 0;
  color: var(--el-text-color-primary);
  font-size: 18px;
}

.test-buttons {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.test-results {
  border-top: 1px solid var(--el-border-color-lighter);
  padding-top: 20px;
}

.test-results h3 {
  margin: 0 0 16px 0;
  color: var(--el-text-color-primary);
  font-size: 16px;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px solid var(--el-border-color-extra-light);
}

.result-item:last-child {
  border-bottom: none;
}

.result-message {
  flex: 1;
  color: var(--el-text-color-regular);
}

.response-data {
  margin-top: 20px;
}

.response-data h4 {
  margin: 0 0 12px 0;
  color: var(--el-text-color-primary);
}

.json-viewer {
  font-family: 'Courier New', monospace;
  font-size: 12px;
}

/* 响应式 */
@media (max-width: 768px) {
  .mock-test-page {
    padding: 16px;
  }
  
  .card-header {
    flex-direction: column;
    gap: 16px;
    align-items: stretch;
  }
  
  .test-buttons {
    flex-direction: column;
  }
  
  .result-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
}
</style>
