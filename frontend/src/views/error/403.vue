<!-- 403 权限不足页面 -->
<template>
  <div class="error-page">
    <div class="error-container">
      <div class="error-content">
        <!-- 403 图标 -->
        <div class="error-icon">
          <el-icon :size="120" color="#ff6b6b">
            <Lock />
          </el-icon>
        </div>
        
        <!-- 错误信息 -->
        <div class="error-info">
          <h1 class="error-code">403</h1>
          <h2 class="error-title">权限不足</h2>
          <p class="error-description">
            抱歉，您没有权限访问此页面。请联系管理员获取相应权限。
          </p>
          
          <!-- 可能的原因 -->
          <div class="error-reasons">
            <h3>可能的原因：</h3>
            <ul>
              <li>您的账户权限级别不足</li>
              <li>访问的资源需要特殊权限</li>
              <li>会话已过期，请重新登录</li>
              <li>账户被禁用或限制</li>
            </ul>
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
            <el-button @click="reLogin">
              <el-icon><User /></el-icon>
              重新登录
            </el-button>
            <el-button @click="contactAdmin">
              <el-icon><Service /></el-icon>
              联系管理员
            </el-button>
          </div>
        </div>
      </div>
      
      <!-- 装饰性元素 -->
      <div class="decoration">
        <div class="decoration-item decoration-1"></div>
        <div class="decoration-item decoration-2"></div>
        <div class="decoration-item decoration-3"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { Lock, ArrowLeft, House, User, Service } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { showMessage } from '@/utils/message'

const router = useRouter()
const userStore = useUserStore()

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

// 重新登录
const reLogin = async () => {
  try {
    await ElMessageBox.confirm(
      '重新登录将清除当前会话信息，是否继续？',
      '确认重新登录',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 清除用户信息并跳转到登录页
    await userStore.logout()
    router.push('/login')
    
  } catch {
    // 用户取消
  }
}

// 联系管理员
const contactAdmin = async () => {
  try {
    await ElMessageBox.alert(
      `如需获取相应权限，请联系系统管理员：
      
📧 邮箱：admin@property.com
📞 电话：400-123-4567
🕒 工作时间：周一至周五 9:00-18:00

请提供您的用户名和需要访问的功能模块信息。`,
      '联系管理员',
      {
        confirmButtonText: '我知道了',
        type: 'info',
        dangerouslyUseHTMLString: false
      }
    )
  } catch {
    // 用户关闭
  }
}

// 页面加载时记录访问日志
const logAccess = () => {
  // TODO: 记录403页面访问日志
  console.log('403页面访问:', {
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
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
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
  max-width: 800px;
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
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% {
    transform: scale(1);
  }
  50% {
    transform: scale(1.05);
  }
  100% {
    transform: scale(1);
  }
}

.error-code {
  font-size: 120px;
  font-weight: 900;
  color: #ff6b6b;
  margin: 0 0 20px 0;
  text-shadow: 0 4px 8px rgba(255, 107, 107, 0.3);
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
  max-width: 500px;
  margin-left: auto;
  margin-right: auto;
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
  color: #ff6b6b;
  font-weight: bold;
  position: absolute;
  left: 0;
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
  animation: float 6s ease-in-out infinite;
}

.decoration-1 {
  width: 80px;
  height: 80px;
  top: 10%;
  left: 10%;
  animation-delay: 0s;
}

.decoration-2 {
  width: 120px;
  height: 120px;
  top: 70%;
  right: 10%;
  animation-delay: 2s;
}

.decoration-3 {
  width: 60px;
  height: 60px;
  top: 20%;
  right: 20%;
  animation-delay: 4s;
}

@keyframes float {
  0%, 100% {
    transform: translateY(0px);
  }
  50% {
    transform: translateY(-20px);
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
  
  .error-actions {
    flex-direction: column;
    align-items: center;
  }
  
  .error-actions .el-button {
    width: 100%;
    max-width: 280px;
  }
  
  .error-reasons {
    padding: 20px;
    margin: 30px 0;
  }
  
  .error-reasons h3 {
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
  
  .error-reasons {
    background: rgba(255, 255, 255, 0.05);
  }
  
  .error-reasons h3 {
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
  
  .error-actions {
    display: none;
  }
  
  .decoration {
    display: none;
  }
}
</style>
