// 聊天室页面
<template>
  <div class="chat-room">
    <!-- 聊天头部 -->
    <div class="chat-header">
      <div class="header-left">
        <el-button 
          :icon="ArrowLeft" 
          @click="goBack"
          class="back-btn"
        />
        <div class="chat-info">
          <div class="chat-avatar">
            <el-avatar :size="40" :src="chatInfo?.avatar">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div v-if="chatInfo?.online" class="online-indicator"></div>
          </div>
          <div class="chat-details">
            <h3 class="chat-name">{{ chatInfo?.name }}</h3>
            <span class="chat-status">
              {{ getChatStatus() }}
            </span>
          </div>
        </div>
      </div>
      <div class="header-right">
        <el-dropdown @command="handleCommand">
          <el-button :icon="MoreFilled" circle />
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="info">聊天信息</el-dropdown-item>
              <el-dropdown-item command="clear">清空聊天记录</el-dropdown-item>
              <el-dropdown-item v-if="chatInfo?.type === 'group'" command="members">群成员</el-dropdown-item>
              <el-dropdown-item command="mute" divided>{{ isMuted ? '取消免打扰' : '免打扰' }}</el-dropdown-item>
              <el-dropdown-item command="leave" class="danger">{{ chatInfo?.type === 'group' ? '退出群聊' : '删除聊天' }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </div>

    <!-- 消息列表 -->
    <div class="message-container" ref="messageContainer">
      <div v-loading="loadingMessages" class="message-list">
        <!-- 历史消息加载提示 -->
        <div v-if="hasMoreMessages" class="load-more">
          <el-button 
            text 
            size="small" 
            @click="loadMoreMessages"
            :loading="loadingMore"
          >
            加载更多消息
          </el-button>
        </div>

        <!-- 消息列表 -->
        <div
          v-for="message in messages"
          :key="message.id"
          :class="['message-item', { 'own-message': message.sender_id === currentUserId }]"
        >
          <!-- 时间分隔线 -->
          <div v-if="shouldShowTimeSpeparator(message)" class="time-separator">
            {{ formatMessageTime(message.created_at, true) }}
          </div>

          <div class="message-wrapper">
            <!-- 头像 -->
            <div v-if="message.sender_id !== currentUserId" class="message-avatar">
              <el-avatar :size="32" :src="message.sender?.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
            </div>

            <div class="message-content">
              <!-- 发送者信息 -->
              <div 
                v-if="chatInfo?.type === 'group' && message.sender_id !== currentUserId" 
                class="sender-info"
              >
                <span class="sender-name">{{ message.sender?.real_name || message.sender?.username }}</span>
                <span class="message-time">{{ formatMessageTime(message.created_at) }}</span>
              </div>

              <!-- 消息主体 -->
              <div class="message-body">
                <!-- 文本消息 -->
                <div v-if="message.type === 'text'" class="text-message">
                  {{ message.content }}
                </div>

                <!-- 图片消息 -->
                <div v-else-if="message.type === 'image'" class="image-message">
                  <el-image
                    :src="message.content"
                    fit="cover"
                    :preview-src-list="[message.content]"
                    preview-teleported
                    class="message-image"
                  />
                </div>

                <!-- 文件消息 -->
                <div v-else-if="message.type === 'file'" class="file-message">
                  <div class="file-info">
                    <el-icon size="24"><Document /></el-icon>
                    <div class="file-details">
                      <div class="file-name">{{ getFileName(message.content) }}</div>
                      <div class="file-size">{{ message.file_size || '未知大小' }}</div>
                    </div>
                    <el-button 
                      type="primary" 
                      size="small" 
                      @click="downloadFile(message.content)"
                    >
                      下载
                    </el-button>
                  </div>
                </div>

                <!-- 系统消息 -->
                <div v-else-if="message.type === 'system'" class="system-message">
                  {{ message.content }}
                </div>
              </div>

              <!-- 消息状态 -->
              <div 
                v-if="message.sender_id === currentUserId" 
                class="message-status"
              >
                <span class="message-time">{{ formatMessageTime(message.created_at) }}</span>
                <el-icon 
                  v-if="message.status === 'sending'" 
                  class="status-icon sending"
                >
                  <Loading />
                </el-icon>
                <el-icon 
                  v-else-if="message.status === 'sent'" 
                  class="status-icon sent"
                >
                  <Check />
                </el-icon>
                <el-icon 
                  v-else-if="message.status === 'read'" 
                  class="status-icon read"
                >
                  <Select />
                </el-icon>
                <el-icon 
                  v-else-if="message.status === 'failed'" 
                  class="status-icon failed"
                  @click="resendMessage(message)"
                >
                  <CircleClose />
                </el-icon>
              </div>
            </div>

            <!-- 自己的头像 -->
            <div v-if="message.sender_id === currentUserId" class="message-avatar">
              <el-avatar :size="32" :src="currentUser?.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
            </div>
          </div>
        </div>

        <!-- 正在输入提示 -->
        <div v-if="typingUsers.length > 0" class="typing-indicator">
          <div class="typing-dots">
            <span></span>
            <span></span>
            <span></span>
          </div>
          <span class="typing-text">
            {{ getTypingText() }}
          </span>
        </div>
      </div>
    </div>

    <!-- 输入区域 -->
    <div class="input-area">
      <!-- 工具栏 -->
      <div class="input-toolbar">
        <el-button 
          :icon="PictureRounded" 
          circle 
          size="small"
          @click="selectImage"
        />
        <el-button 
          :icon="Paperclip" 
          circle 
          size="small"
          @click="selectFile"
        />
        <el-button 
          :icon="Microphone" 
          circle 
          size="small"
          @click="startVoiceRecord"
        />
      </div>

      <!-- 输入框 -->
      <div class="input-wrapper">
        <el-input
          v-model="messageInput"
          type="textarea"
          :rows="1"
          :autosize="{ minRows: 1, maxRows: 4 }"
          placeholder="输入消息..."
          @keydown.enter.exact="sendMessage"
          @keydown.shift.enter="addNewLine"
          @input="handleTyping"
          @blur="stopTyping"
          class="message-input"
        />
        <el-button
          type="primary"
          :disabled="!messageInput.trim()"
          @click="sendMessage"
          class="send-btn"
        >
          发送
        </el-button>
      </div>
    </div>

    <!-- 隐藏的文件输入 -->
    <input
      ref="imageInput"
      type="file"
      accept="image/*"
      multiple
      style="display: none"
      @change="handleImageSelect"
    />
    <input
      ref="fileInput"
      type="file"
      multiple
      style="display: none"
      @change="handleFileSelect"
    />

    <!-- 聊天信息对话框 -->
    <el-drawer
      v-model="showChatInfo"
      title="聊天信息"
      size="400px"
    >
      <div v-if="chatInfo" class="chat-info-content">
        <div class="info-section">
          <div class="info-avatar">
            <el-avatar :size="80" :src="chatInfo.avatar">
              <el-icon><User /></el-icon>
            </el-avatar>
          </div>
          <h3>{{ chatInfo.name }}</h3>
          <p v-if="chatInfo.type === 'group'">{{ chatInfo.members?.length }} 名成员</p>
        </div>

        <div v-if="chatInfo.type === 'group'" class="info-section">
          <h4>群成员</h4>
          <div class="member-list">
            <div
              v-for="member in chatInfo.members"
              :key="member.id"
              class="member-item"
            >
              <el-avatar :size="32" :src="member.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
              <span class="member-name">{{ member.name }}</span>
              <el-tag v-if="member.role" size="small" type="info">
                {{ getRoleLabel(member.role) }}
              </el-tag>
            </div>
          </div>
        </div>

        <div class="info-section">
          <h4>聊天设置</h4>
          <div class="setting-item">
            <span>免打扰</span>
            <el-switch v-model="isMuted" @change="toggleMute" />
          </div>
        </div>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { 
  ArrowLeft, 
  MoreFilled, 
  User, 
  PictureRounded, 
  Paperclip, 
  Microphone,
  Document,
  Loading,
  Check,
  Select,
  CircleClose
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// DOM引用
const messageContainer = ref<HTMLElement>()
const imageInput = ref<HTMLInputElement>()
const fileInput = ref<HTMLInputElement>()

// 当前用户信息
const currentUser = computed(() => userStore.userInfo)
const currentUserId = computed(() => currentUser.value?.id)

// 聊天信息
const chatInfo = ref<any>(null)
const loadingMessages = ref(false)
const loadingMore = ref(false)
const hasMoreMessages = ref(true)

// 消息相关
const messages = ref<any[]>([])
const messageInput = ref('')
const sendingMessage = ref(false)

// 正在输入
const typingUsers = ref<any[]>([])
const typingTimer = ref<NodeJS.Timeout>()

// 设置
const isMuted = ref(false)
const showChatInfo = ref(false)

// WebSocket连接
let websocket: WebSocket | null = null

// 获取聊天状态
const getChatStatus = () => {
  if (!chatInfo.value) return ''
  
  if (chatInfo.value.type === 'group') {
    return `${chatInfo.value.members?.length || 0} 名成员`
  } else {
    return chatInfo.value.online ? '在线' : '离线'
  }
}

// 获取角色标签
const getRoleLabel = (role: string) => {
  const roleMap: Record<string, string> = {
    admin: '管理员',
    manager: '经理',
    staff: '员工',
    resident: '业主'
  }
  return roleMap[role] || role
}

// 获取文件名
const getFileName = (url: string) => {
  return url.split('/').pop() || '未知文件'
}

// 判断是否显示时间分隔线
const shouldShowTimeSpeparator = (message: any, index?: number) => {
  if (index === undefined) {
    index = messages.value.findIndex(m => m.id === message.id)
  }
  
  if (index === 0) return true
  
  const prevMessage = messages.value[index - 1]
  const currentTime = new Date(message.created_at)
  const prevTime = new Date(prevMessage.created_at)
  
  // 如果时间差超过5分钟，显示时间分隔线
  return currentTime.getTime() - prevTime.getTime() > 5 * 60 * 1000
}

// 格式化消息时间
const formatMessageTime = (time: string, isDateSeparator = false) => {
  const now = new Date()
  const messageTime = new Date(time)
  
  if (isDateSeparator) {
    const isToday = now.toDateString() === messageTime.toDateString()
    const isYesterday = new Date(now.getTime() - 24 * 60 * 60 * 1000).toDateString() === messageTime.toDateString()
    
    if (isToday) {
      return `今天 ${formatDate(time, 'HH:mm')}`
    } else if (isYesterday) {
      return `昨天 ${formatDate(time, 'HH:mm')}`
    } else {
      return formatDate(time, 'MM-DD HH:mm')
    }
  } else {
    return formatDate(time, 'HH:mm')
  }
}

// 获取正在输入的文本
const getTypingText = () => {
  if (typingUsers.value.length === 1) {
    return `${typingUsers.value[0].name} 正在输入...`
  } else if (typingUsers.value.length > 1) {
    return `${typingUsers.value.length} 人正在输入...`
  }
  return ''
}

// 返回上一页
const goBack = () => {
  router.push('/chat')
}

// 处理命令
const handleCommand = (command: string) => {
  switch (command) {
    case 'info':
      showChatInfo.value = true
      break
    case 'clear':
      clearMessages()
      break
    case 'members':
      showChatInfo.value = true
      break
    case 'mute':
      toggleMute()
      break
    case 'leave':
      leaveChat()
      break
  }
}

// 清空聊天记录
const clearMessages = async () => {
  try {
    await ElMessageBox.confirm('确定要清空聊天记录吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // TODO: 调用API清空聊天记录
    messages.value = []
    showMessage.success('聊天记录已清空')
  } catch (error) {
    // 用户取消
  }
}

// 切换免打扰
const toggleMute = async () => {
  try {
    // TODO: 调用API设置免打扰
    showMessage.success(isMuted.value ? '已开启免打扰' : '已关闭免打扰')
  } catch (error: any) {
    console.error('设置免打扰失败:', error)
    showMessage.error('设置失败')
  }
}

// 离开聊天
const leaveChat = async () => {
  try {
    const action = chatInfo.value?.type === 'group' ? '退出群聊' : '删除聊天'
    await ElMessageBox.confirm(`确定要${action}吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // TODO: 调用API离开聊天
    showMessage.success(`${action}成功`)
    router.push('/chat')
  } catch (error) {
    // 用户取消
  }
}

// 加载更多消息
const loadMoreMessages = async () => {
  try {
    loadingMore.value = true
    // TODO: 调用API加载更多历史消息
    // 模拟延迟
    await new Promise(resolve => setTimeout(resolve, 1000))
    hasMoreMessages.value = false
  } catch (error: any) {
    console.error('加载历史消息失败:', error)
    showMessage.error('加载失败')
  } finally {
    loadingMore.value = false
  }
}

// 发送消息
const sendMessage = async () => {
  const content = messageInput.value.trim()
  if (!content || sendingMessage.value) return

  try {
    sendingMessage.value = true
    
    const message = {
      id: Date.now(), // 临时ID
      content,
      type: 'text',
      sender_id: currentUserId.value,
      sender: currentUser.value,
      created_at: new Date().toISOString(),
      status: 'sending'
    }
    
    messages.value.push(message)
    messageInput.value = ''
    
    // 滚动到底部
    await nextTick()
    scrollToBottom()
    
    // TODO: 通过WebSocket发送消息
    // 模拟发送成功
    setTimeout(() => {
      message.status = 'sent'
    }, 1000)
    
  } catch (error: any) {
    console.error('发送消息失败:', error)
    showMessage.error('发送失败')
    
    // 更新消息状态为失败
    const message = messages.value[messages.value.length - 1]
    if (message) {
      message.status = 'failed'
    }
  } finally {
    sendingMessage.value = false
  }
}

// 换行
const addNewLine = () => {
  messageInput.value += '\n'
}

// 处理输入事件
const handleTyping = () => {
  // TODO: 发送正在输入状态
  if (typingTimer.value) {
    clearTimeout(typingTimer.value)
  }
  
  typingTimer.value = setTimeout(() => {
    stopTyping()
  }, 3000)
}

// 停止输入
const stopTyping = () => {
  if (typingTimer.value) {
    clearTimeout(typingTimer.value)
    typingTimer.value = undefined
  }
  // TODO: 发送停止输入状态
}

// 重发消息
const resendMessage = async (message: any) => {
  message.status = 'sending'
  
  try {
    // TODO: 重新发送消息
    setTimeout(() => {
      message.status = 'sent'
    }, 1000)
  } catch (error: any) {
    console.error('重发消息失败:', error)
    message.status = 'failed'
    showMessage.error('重发失败')
  }
}

// 选择图片
const selectImage = () => {
  imageInput.value?.click()
}

// 选择文件
const selectFile = () => {
  fileInput.value?.click()
}

// 开始语音录制
const startVoiceRecord = () => {
  showMessage.info('语音功能开发中...')
}

// 处理图片选择
const handleImageSelect = async (event: Event) => {
  const files = (event.target as HTMLInputElement).files
  if (!files) return

  for (const file of files) {
    await uploadAndSendImage(file)
  }
}

// 处理文件选择
const handleFileSelect = async (event: Event) => {
  const files = (event.target as HTMLInputElement).files
  if (!files) return

  for (const file of files) {
    await uploadAndSendFile(file)
  }
}

// 上传并发送图片
const uploadAndSendImage = async (file: File) => {
  try {
    // TODO: 上传图片到服务器
    const imageUrl = URL.createObjectURL(file) // 临时URL
    
    const message = {
      id: Date.now(),
      content: imageUrl,
      type: 'image',
      sender_id: currentUserId.value,
      sender: currentUser.value,
      created_at: new Date().toISOString(),
      status: 'sending'
    }
    
    messages.value.push(message)
    
    // 滚动到底部
    await nextTick()
    scrollToBottom()
    
    // 模拟上传成功
    setTimeout(() => {
      message.status = 'sent'
    }, 2000)
    
  } catch (error: any) {
    console.error('发送图片失败:', error)
    showMessage.error('发送图片失败')
  }
}

// 上传并发送文件
const uploadAndSendFile = async (file: File) => {
  try {
    // TODO: 上传文件到服务器
    const fileUrl = `/uploads/files/${file.name}` // 临时URL
    
    const message = {
      id: Date.now(),
      content: fileUrl,
      type: 'file',
      file_size: formatFileSize(file.size),
      sender_id: currentUserId.value,
      sender: currentUser.value,
      created_at: new Date().toISOString(),
      status: 'sending'
    }
    
    messages.value.push(message)
    
    // 滚动到底部
    await nextTick()
    scrollToBottom()
    
    // 模拟上传成功
    setTimeout(() => {
      message.status = 'sent'
    }, 3000)
    
  } catch (error: any) {
    console.error('发送文件失败:', error)
    showMessage.error('发送文件失败')
  }
}

// 格式化文件大小
const formatFileSize = (bytes: number) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 下载文件
const downloadFile = (url: string) => {
  const link = document.createElement('a')
  link.href = url
  link.download = getFileName(url)
  link.click()
}

// 滚动到底部
const scrollToBottom = () => {
  if (messageContainer.value) {
    messageContainer.value.scrollTop = messageContainer.value.scrollHeight
  }
}

// 初始化WebSocket
const initWebSocket = () => {
  // TODO: 建立WebSocket连接
  const chatId = route.params.id
  // websocket = new WebSocket(`ws://localhost:8000/ws/chat/${chatId}`)
  
  // websocket.onmessage = (event) => {
  //   const data = JSON.parse(event.data)
  //   handleWebSocketMessage(data)
  // }
}

// 处理WebSocket消息
const handleWebSocketMessage = (data: any) => {
  switch (data.type) {
    case 'message':
      messages.value.push(data.message)
      scrollToBottom()
      break
    case 'typing':
      if (data.user_id !== currentUserId.value) {
        const existingUser = typingUsers.value.find(u => u.id === data.user_id)
        if (!existingUser) {
          typingUsers.value.push(data.user)
        }
      }
      break
    case 'stop_typing':
      typingUsers.value = typingUsers.value.filter(u => u.id !== data.user_id)
      break
  }
}

// 加载聊天信息和消息
const loadChatData = async () => {
  try {
    loadingMessages.value = true
    const chatId = parseInt(route.params.id as string)
    
    // TODO: 调用API获取聊天信息和消息
    // 模拟数据
    chatInfo.value = {
      id: chatId,
      name: chatId === 1 ? '物业管理群' : chatId === 2 ? '维修师傅' : '邻居交流群',
      type: chatId === 2 ? 'private' : 'group',
      avatar: '',
      online: chatId === 2,
      members: chatId !== 2 ? [
        { id: 1, name: '物业管理员', role: 'admin', avatar: '' },
        { id: 2, name: '张三', role: 'resident', avatar: '' },
        { id: 3, name: '李四', role: 'resident', avatar: '' }
      ] : undefined
    }
    
    // 模拟消息数据
    messages.value = [
      {
        id: 1,
        content: '大家好，欢迎加入群聊！',
        type: 'text',
        sender_id: 1,
        sender: { id: 1, real_name: '物业管理员', avatar: '' },
        created_at: '2024-01-15T09:00:00Z',
        status: 'read'
      },
      {
        id: 2,
        content: '你好，有什么需要帮助的吗？',
        type: 'text',
        sender_id: 2,
        sender: { id: 2, real_name: '张三', avatar: '' },
        created_at: '2024-01-15T09:05:00Z',
        status: 'read'
      }
    ]
    
    // 滚动到底部
    await nextTick()
    scrollToBottom()
    
  } catch (error: any) {
    console.error('加载聊天数据失败:', error)
    showMessage.error('加载聊天数据失败')
  } finally {
    loadingMessages.value = false
  }
}

onMounted(() => {
  loadChatData()
  initWebSocket()
})

onUnmounted(() => {
  if (websocket) {
    websocket.close()
  }
  if (typingTimer.value) {
    clearTimeout(typingTimer.value)
  }
})

// 监听路由变化
watch(() => route.params.id, () => {
  if (route.params.id) {
    loadChatData()
  }
})
</script>

<style scoped>
.chat-room {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f5f5f5;
}

.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  background: #fff;
  border-bottom: 1px solid var(--el-border-color-light);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.back-btn {
  padding: 8px;
}

.chat-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.chat-avatar {
  position: relative;
}

.online-indicator {
  position: absolute;
  bottom: 2px;
  right: 2px;
  width: 12px;
  height: 12px;
  background: #67c23a;
  border: 2px solid #fff;
  border-radius: 50%;
}

.chat-details {
  display: flex;
  flex-direction: column;
}

.chat-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0 0 2px 0;
}

.chat-status {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.message-container {
  flex: 1;
  overflow-y: auto;
  background: #f5f5f5;
}

.message-list {
  padding: 16px;
  min-height: 100%;
}

.load-more {
  text-align: center;
  margin-bottom: 16px;
}

.message-item {
  margin-bottom: 20px;
}

.time-separator {
  text-align: center;
  margin: 16px 0;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.message-wrapper {
  display: flex;
  gap: 8px;
  align-items: flex-end;
}

.own-message .message-wrapper {
  flex-direction: row-reverse;
}

.message-avatar {
  flex-shrink: 0;
}

.message-content {
  flex: 1;
  min-width: 0;
}

.sender-info {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
  font-size: 12px;
}

.sender-name {
  color: var(--el-text-color-regular);
  font-weight: 500;
}

.message-time {
  color: var(--el-text-color-placeholder);
}

.message-body {
  display: inline-block;
  max-width: 70%;
  word-break: break-word;
}

.own-message .message-body {
  margin-left: auto;
}

.text-message {
  background: #fff;
  padding: 12px 16px;
  border-radius: 12px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  white-space: pre-wrap;
}

.own-message .text-message {
  background: var(--el-color-primary);
  color: #fff;
}

.image-message {
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
}

.message-image {
  max-width: 200px;
  max-height: 200px;
  border-radius: 8px;
}

.file-message {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
}

.file-info {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
}

.file-details {
  flex: 1;
  min-width: 0;
}

.file-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
  margin-bottom: 2px;
}

.file-size {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.system-message {
  text-align: center;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
  background: rgba(0, 0, 0, 0.05);
  padding: 6px 12px;
  border-radius: 12px;
  display: inline-block;
}

.message-status {
  display: flex;
  align-items: center;
  gap: 4px;
  justify-content: flex-end;
  margin-top: 4px;
  font-size: 12px;
}

.status-icon {
  font-size: 14px;
  cursor: pointer;
}

.status-icon.sending {
  color: var(--el-text-color-placeholder);
  animation: spin 1s linear infinite;
}

.status-icon.sent {
  color: var(--el-text-color-placeholder);
}

.status-icon.read {
  color: var(--el-color-primary);
}

.status-icon.failed {
  color: var(--el-color-danger);
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.typing-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 16px;
}

.typing-dots {
  display: flex;
  gap: 4px;
}

.typing-dots span {
  width: 6px;
  height: 6px;
  background: var(--el-text-color-placeholder);
  border-radius: 50%;
  animation: typing 1.4s infinite;
}

.typing-dots span:nth-child(2) {
  animation-delay: 0.2s;
}

.typing-dots span:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes typing {
  0%, 60%, 100% {
    transform: translateY(0);
  }
  30% {
    transform: translateY(-10px);
  }
}

.typing-text {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.input-area {
  background: #fff;
  border-top: 1px solid var(--el-border-color-light);
  padding: 16px 24px;
}

.input-toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.input-wrapper {
  display: flex;
  gap: 12px;
  align-items: flex-end;
}

.message-input {
  flex: 1;
}

.send-btn {
  flex-shrink: 0;
}

.chat-info-content {
  padding: 16px;
}

.info-section {
  margin-bottom: 24px;
}

.info-section h4 {
  margin-bottom: 12px;
  color: var(--el-text-color-primary);
}

.info-avatar {
  text-align: center;
  margin-bottom: 16px;
}

.member-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.member-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.member-name {
  flex: 1;
  color: var(--el-text-color-primary);
}

.setting-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
}

.danger {
  color: var(--el-color-danger) !important;
}

/* 响应式 */
@media (max-width: 768px) {
  .chat-header {
    padding: 12px 16px;
  }
  
  .message-list {
    padding: 12px;
  }
  
  .message-body {
    max-width: 85%;
  }
  
  .input-area {
    padding: 12px 16px;
  }
  
  .input-toolbar {
    margin-bottom: 8px;
  }
}
</style>
