<!-- 404 页面未找到 -->
<template>
  <div class="error-page">
    <div class="error-container">
      <div class="error-content">
        <!-- 404 图标 -->
        <div class="error-icon">
          <el-icon :size="120" color="#36cfc9">
            <Search />
          </el-icon>
        </div>
        
        <!-- 错误信息 -->
        <div class="error-info">
          <h1 class="error-code">404</h1>
          <h2 class="error-title">页面未找到</h2>
          <p class="error-description">
            抱歉，您访问的页面不存在或已被移除。
          </p>
          
          <!-- 可能的原因 -->
          <div class="error-reasons">
            <h3>可能的原因：</h3>
            <ul>
              <li>页面地址输入错误</li>
              <li>页面已被删除或移动</li>
              <li>链接已过期或失效</li>
              <li>网站正在维护或更新</li>
            </ul>
          </div>
          
          <!-- 搜索框 -->
          <div class="search-section">
            <h3>搜索您需要的内容：</h3>
            <div class="search-wrapper">
              <el-input
                v-model="searchKeyword"
                placeholder="请输入搜索关键词"
                @keyup.enter="handleSearch"
              >
                <template #append>
                  <el-button @click="handleSearch" :loading="searching">
                    <el-icon><Search /></el-icon>
                  </el-button>
                </template>
              </el-input>
            </div>
          </div>
          
          <!-- 快捷导航 -->
          <div class="quick-nav">
            <h3>快捷导航：</h3>
            <div class="nav-links">
              <el-button @click="goHome" type="primary" size="large">
                <el-icon><House /></el-icon>
                首页
              </el-button>
              <el-button @click="goToAnnouncements" size="large">
                <el-icon><Bell /></el-icon>
                公告管理
              </el-button>
              <el-button @click="goToWorkOrders" size="large">
                <el-icon><Tools /></el-icon>
                工单管理
              </el-button>
              <el-button @click="goToChat" size="large">
                <el-icon><ChatDotRound /></el-icon>
                消息中心
              </el-button>
            </div>
          </div>
          
          <!-- 操作按钮 -->
          <div class="error-actions">
            <el-button type="primary" @click="goBack">
              <el-icon><ArrowLeft /></el-icon>
              返回上页
            </el-button>
            <el-button @click="goHome">
              <el-icon><House /></el-icon>
              回到首页
            </el-button>
            <el-button @click="reportProblem">
              <el-icon><Warning /></el-icon>
              报告问题
            </el-button>
            <el-button @click="refreshPage">
              <el-icon><Refresh /></el-icon>
              刷新页面
            </el-button>
          </div>
        </div>
      </div>
      
      <!-- 装饰性元素 -->
      <div class="decoration">
        <div class="decoration-item decoration-1"></div>
        <div class="decoration-item decoration-2"></div>
        <div class="decoration-item decoration-3"></div>
        <div class="decoration-item decoration-4"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { 
  Search, 
  ArrowLeft, 
  House, 
  Warning, 
  Refresh,
  Bell,
  Tools,
  ChatDotRound
} from '@element-plus/icons-vue'
import { showMessage } from '@/utils/message'

const router = useRouter()

// 搜索相关
const searchKeyword = ref('')
const searching = ref(false)

// 返回上一页
const goBack = () => {
  // 检查是否有历史记录
  if (window.history.length > 1) {
    router.go(-1)
  } else {
    goHome()
  }
}

// 回到首页
const goHome = () => {
  router.push('/')
}

// 导航到公告管理
const goToAnnouncements = () => {
  router.push('/announcements')
}

// 导航到工单管理
const goToWorkOrders = () => {
  router.push('/work-orders')
}

// 导航到消息中心
const goToChat = () => {
  router.push('/chat')
}

// 搜索功能
const handleSearch = async () => {
  if (!searchKeyword.value.trim()) {
    showMessage.warning('请输入搜索关键词')
    return
  }
  
  searching.value = true
  
  try {
    // TODO: 实现搜索功能
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // 模拟搜索结果处理
    showMessage.info(`正在搜索"${searchKeyword.value}"...`)
    
    // 这里可以跳转到搜索结果页面
    // router.push(`/search?q=${encodeURIComponent(searchKeyword.value)}`)
    
  } catch (error) {
    console.error('搜索失败:', error)
    showMessage.error('搜索失败，请稍后重试')
  } finally {
    searching.value = false
  }
}

// 报告问题
const reportProblem = async () => {
  try {
    await ElMessageBox.prompt(
      '请描述您遇到的问题，我们会尽快处理：',
      '报告问题',
      {
        confirmButtonText: '提交',
        cancelButtonText: '取消',
        inputType: 'textarea',
        inputPlaceholder: '请详细描述问题...',
        inputValidator: (value: string) => {
          if (!value || value.trim().length < 10) {
            return '问题描述至少需要10个字符'
          }
          return true
        }
      }
    )
    
    // TODO: 提交问题报告到后端
    showMessage.success('问题报告已提交，感谢您的反馈！')
    
  } catch {
    // 用户取消
  }
}

// 刷新页面
const refreshPage = () => {
  window.location.reload()
}

// 页面加载时记录访问日志
const logAccess = () => {
  // TODO: 记录404页面访问日志
  console.log('404页面访问:', {
    url: window.location.href,
    referrer: document.referrer,
    userAgent: navigator.userAgent,
    timestamp: new Date().toISOString()
  })
}

// 组件挂载时执行
logAccess()
</script>

<style scoped>
.error-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #36cfc9 0%, #52c41a 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  position: relative;
  overflow: hidden;
}

.error-container {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 900px;
}

.error-content {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 20px;
  padding: 60px 40px;
  text-align: center;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.error-icon {
  margin-bottom: 30px;
  animation: bounce 2s infinite;
}

@keyframes bounce {
  0%, 20%, 50%, 80%, 100% {
    transform: translateY(0);
  }
  40% {
    transform: translateY(-10px);
  }
  60% {
    transform: translateY(-5px);
  }
}

.error-code {
  font-size: 120px;
  font-weight: 900;
  color: #36cfc9;
  margin: 0 0 20px 0;
  text-shadow: 0 4px 8px rgba(54, 207, 201, 0.3);
  line-height: 1;
}

.error-title {
  font-size: 36px;
  font-weight: 700;
  color: #2c3e50;
  margin: 0 0 20px 0;
}

.error-description {
  font-size: 18px;
  color: #7f8c8d;
  margin: 0 0 40px 0;
  line-height: 1.6;
}

.error-reasons {
  background: #f8f9fa;
  border-radius: 12px;
  padding: 30px;
  margin: 40px 0;
  text-align: left;
  max-width: 500px;
  margin-left: auto;
  margin-right: auto;
}

.error-reasons h3 {
  color: #2c3e50;
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 15px 0;
}

.error-reasons ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

.error-reasons li {
  color: #7f8c8d;
  font-size: 16px;
  line-height: 1.8;
  position: relative;
  padding-left: 25px;
  margin-bottom: 8px;
}

.error-reasons li::before {
  content: '•';
  color: #36cfc9;
  font-weight: bold;
  position: absolute;
  left: 0;
}

.search-section {
  margin: 40px 0;
  max-width: 500px;
  margin-left: auto;
  margin-right: auto;
}

.search-section h3 {
  color: #2c3e50;
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 20px 0;
}

.search-wrapper {
  width: 100%;
}

.quick-nav {
  margin: 40px 0;
}

.quick-nav h3 {
  color: #2c3e50;
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 20px 0;
}

.nav-links {
  display: flex;
  justify-content: center;
  gap: 16px;
  flex-wrap: wrap;
}

.nav-links .el-button {
  border-radius: 20px;
  font-weight: 500;
  transition: all 0.3s;
}

.nav-links .el-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.15);
}

.error-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  flex-wrap: wrap;
  margin-top: 40px;
}

.error-actions .el-button {
  padding: 14px 28px;
  font-size: 16px;
  border-radius: 25px;
  font-weight: 500;
  transition: all 0.3s;
  min-width: 140px;
}

.error-actions .el-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.15);
}

/* 装饰性元素 */
.decoration {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
  z-index: 1;
}

.decoration-item {
  position: absolute;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 50%;
  animation: float 8s ease-in-out infinite;
}

.decoration-1 {
  width: 100px;
  height: 100px;
  top: 5%;
  left: 5%;
  animation-delay: 0s;
}

.decoration-2 {
  width: 150px;
  height: 150px;
  top: 60%;
  right: 5%;
  animation-delay: 2s;
}

.decoration-3 {
  width: 80px;
  height: 80px;
  top: 15%;
  right: 15%;
  animation-delay: 4s;
}

.decoration-4 {
  width: 120px;
  height: 120px;
  bottom: 10%;
  left: 20%;
  animation-delay: 6s;
}

@keyframes float {
  0%, 100% {
    transform: translateY(0px) rotate(0deg);
  }
  50% {
    transform: translateY(-20px) rotate(180deg);
  }
}

/* 响应式设计 */
@media (max-width: 768px) {
  .error-page {
    padding: 16px;
  }
  
  .error-content {
    padding: 40px 24px;
  }
  
  .error-code {
    font-size: 80px;
  }
  
  .error-title {
    font-size: 28px;
  }
  
  .error-description {
    font-size: 16px;
  }
  
  .error-actions,
  .nav-links {
    flex-direction: column;
    align-items: center;
  }
  
  .error-actions .el-button,
  .nav-links .el-button {
    width: 100%;
    max-width: 280px;
  }
  
  .error-reasons,
  .search-section {
    padding: 20px;
    margin: 30px 0;
  }
  
  .error-reasons h3,
  .search-section h3,
  .quick-nav h3 {
    font-size: 16px;
  }
  
  .error-reasons li {
    font-size: 14px;
  }
}

@media (max-width: 480px) {
  .error-code {
    font-size: 60px;
  }
  
  .error-title {
    font-size: 24px;
  }
  
  .error-description {
    font-size: 14px;
  }
  
  .error-content {
    padding: 30px 20px;
  }
  
  .nav-links {
    gap: 12px;
  }
}

/* 深色模式支持 */
@media (prefers-color-scheme: dark) {
  .error-content {
    background: rgba(30, 30, 30, 0.95);
    color: #e0e0e0;
  }
  
  .error-title {
    color: #ffffff;
  }
  
  .error-description {
    color: #b0b0b0;
  }
  
  .error-reasons,
  .search-section {
    background: rgba(255, 255, 255, 0.05);
  }
  
  .error-reasons h3,
  .search-section h3,
  .quick-nav h3 {
    color: #ffffff;
  }
  
  .error-reasons li {
    color: #b0b0b0;
  }
}

/* 打印样式 */
@media print {
  .error-page {
    background: white;
    color: black;
  }
  
  .error-content {
    background: white;
    box-shadow: none;
    border: 1px solid #ccc;
  }
  
  .error-actions,
  .search-section,
  .quick-nav {
    display: none;
  }
  
  .decoration {
    display: none;
  }
}
</style>
