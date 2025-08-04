// 聊天列表页面
<template>
  <div class="chat-list-page">
    <div class="page-header">
      <div class="header-left">
        <h1 class="page-title">聊天</h1>
        <el-badge :value="unreadCount" :hidden="unreadCount === 0">
          <el-icon size="24"><ChatDotSquare /></el-icon>
        </el-badge>
      </div>
      <div class="header-right">
        <el-button type="primary" @click="showCreateChat = true">
          新建聊天
        </el-button>
      </div>
    </div>

    <div class="chat-content">
      <!-- 侧边栏 -->
      <div class="chat-sidebar">
        <!-- 搜索 -->
        <div class="search-box">
          <el-input
            v-model="searchQuery"
            placeholder="搜索聊天记录"
            :prefix-icon="Search"
            clearable
          />
        </div>

        <!-- 聊天分类 -->
        <div class="chat-categories">
          <el-button
            v-for="category in categories"
            :key="category.key"
            :type="activeCategory === category.key ? 'primary' : ''"
            :plain="activeCategory !== category.key"
            size="small"
            @click="activeCategory = category.key"
            class="category-btn"
          >
            {{ category.label }}
            <el-badge 
              v-if="category.count > 0" 
              :value="category.count" 
              class="category-badge"
            />
          </el-button>
        </div>

        <!-- 聊天列表 -->
        <div class="chat-list" v-loading="loading">
          <div
            v-for="chat in filteredChats"
            :key="chat.id"
            :class="['chat-item', { 'active': activeChatId === chat.id }]"
            @click="selectChat(chat)"
          >
            <div class="chat-avatar">
              <el-avatar :size="48" :src="chat.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
              <div v-if="chat.online" class="online-indicator"></div>
            </div>
            
            <div class="chat-info">
              <div class="chat-header">
                <span class="chat-name">{{ chat.name }}</span>
                <span class="chat-time">{{ formatChatTime(chat.last_message_time) }}</span>
              </div>
              <div class="chat-preview">
                <span class="last-message">{{ chat.last_message }}</span>
                <div class="chat-badges">
                  <el-badge
                    v-if="chat.unread_count > 0"
                    :value="chat.unread_count"
                    :max="99"
                    class="unread-badge"
                  />
                  <el-tag
                    v-if="chat.type === 'group'"
                    size="small"
                    type="info"
                  >
                    群聊
                  </el-tag>
                </div>
              </div>
            </div>
          </div>

          <!-- 空状态 -->
          <div v-if="filteredChats.length === 0 && !loading" class="empty-state">
            <el-empty description="暂无聊天记录">
              <el-button type="primary" @click="showCreateChat = true">
                开始新的聊天
              </el-button>
            </el-empty>
          </div>
        </div>
      </div>

      <!-- 聊天区域 -->
      <div class="chat-main">
        <div v-if="!activeChatId" class="welcome-area">
          <el-result
            icon="success"
            title="选择一个聊天开始对话"
            sub-title="从左侧选择一个聊天记录，或者创建新的聊天"
          >
            <template #extra>
              <el-button type="primary" @click="showCreateChat = true">
                新建聊天
              </el-button>
            </template>
          </el-result>
        </div>
        
        <router-view v-else />
      </div>
    </div>

    <!-- 新建聊天对话框 -->
    <el-dialog
      v-model="showCreateChat"
      title="新建聊天"
      width="500px"
      @close="resetCreateForm"
    >
      <el-form ref="createFormRef" :model="createForm" label-width="80px">
        <el-form-item label="聊天类型">
          <el-radio-group v-model="createForm.type">
            <el-radio label="private">私聊</el-radio>
            <el-radio label="group">群聊</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item 
          v-if="createForm.type === 'private'" 
          label="选择用户"
          prop="user_id"
        >
          <el-select
            v-model="createForm.user_id"
            placeholder="请选择要聊天的用户"
            filterable
            remote
            :remote-method="searchUsers"
            :loading="searchingUsers"
            style="width: 100%"
          >
            <el-option
              v-for="user in availableUsers"
              :key="user.id"
              :label="user.real_name || user.username"
              :value="user.id"
            >
              <div class="user-option">
                <el-avatar :size="24" :src="user.avatar">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span>{{ user.real_name || user.username }}</span>
                <el-tag v-if="user.role" size="small" type="info">
                  {{ getRoleLabel(user.role) }}
                </el-tag>
              </div>
            </el-option>
          </el-select>
        </el-form-item>

        <el-form-item 
          v-if="createForm.type === 'group'" 
          label="群组名称"
          prop="name"
        >
          <el-input
            v-model="createForm.name"
            placeholder="请输入群组名称"
            maxlength="50"
            show-word-limit
          />
        </el-form-item>

        <el-form-item 
          v-if="createForm.type === 'group'" 
          label="群组成员"
          prop="member_ids"
        >
          <el-select
            v-model="createForm.member_ids"
            multiple
            placeholder="请选择群组成员"
            filterable
            remote
            :remote-method="searchUsers"
            :loading="searchingUsers"
            style="width: 100%"
          >
            <el-option
              v-for="user in availableUsers"
              :key="user.id"
              :label="user.real_name || user.username"
              :value="user.id"
            >
              <div class="user-option">
                <el-avatar :size="24" :src="user.avatar">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span>{{ user.real_name || user.username }}</span>
                <el-tag v-if="user.role" size="small" type="info">
                  {{ getRoleLabel(user.role) }}
                </el-tag>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="showCreateChat = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="createChat"
          :loading="creating"
        >
          创建
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElForm } from 'element-plus'
import { 
  ChatDotSquare, 
  Search, 
  User 
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'

const router = useRouter()
const userStore = useUserStore()

// 表单引用
const createFormRef = ref<InstanceType<typeof ElForm>>()

// 加载状态
const loading = ref(false)
const creating = ref(false)
const searchingUsers = ref(false)

// 搜索查询
const searchQuery = ref('')

// 聊天分类
const activeCategory = ref('all')
const categories = ref([
  { key: 'all', label: '全部', count: 0 },
  { key: 'unread', label: '未读', count: 0 },
  { key: 'group', label: '群聊', count: 0 },
  { key: 'private', label: '私聊', count: 0 }
])

// 当前选中的聊天
const activeChatId = ref<number | null>(null)

// 聊天列表
const chats = ref([
  {
    id: 1,
    name: '物业管理群',
    type: 'group',
    avatar: '',
    last_message: '请各位业主注意，明天将进行小区绿化维护',
    last_message_time: '2024-01-15T10:30:00Z',
    unread_count: 3,
    online: false,
    members: [
      { id: 1, name: '物业管理员', role: 'admin' },
      { id: 2, name: '张三', role: 'resident' },
      { id: 3, name: '李四', role: 'resident' }
    ]
  },
  {
    id: 2,
    name: '维修师傅',
    type: 'private',
    avatar: '/avatars/repair.jpg',
    last_message: '您好，您报修的水管问题我已经处理完毕',
    last_message_time: '2024-01-15T09:15:00Z',
    unread_count: 0,
    online: true,
    user_id: 3
  },
  {
    id: 3,
    name: '邻居交流群',
    type: 'group',
    avatar: '',
    last_message: '大家好，有人知道附近哪里有好的超市吗？',
    last_message_time: '2024-01-14T20:45:00Z',
    unread_count: 1,
    online: false,
    members: [
      { id: 2, name: '张三', role: 'resident' },
      { id: 4, name: '王五', role: 'resident' },
      { id: 5, name: '赵六', role: 'resident' }
    ]
  }
])

// 新建聊天对话框
const showCreateChat = ref(false)
const createForm = reactive({
  type: 'private',
  user_id: undefined as number | undefined,
  name: '',
  member_ids: [] as number[]
})

// 可选用户列表
const availableUsers = ref([
  { id: 2, username: 'zhangsan', real_name: '张三', role: 'resident', avatar: '' },
  { id: 3, username: 'lisi', real_name: '李四', role: 'resident', avatar: '' },
  { id: 4, username: 'wangwu', real_name: '王五', role: 'resident', avatar: '' },
  { id: 5, username: 'zhaoliu', real_name: '赵六', role: 'resident', avatar: '' },
  { id: 6, username: 'repair1', real_name: '维修师傅', role: 'staff', avatar: '' }
])

// 未读消息数量
const unreadCount = computed(() => {
  return chats.value.reduce((total, chat) => total + chat.unread_count, 0)
})

// 过滤后的聊天列表
const filteredChats = computed(() => {
  let filtered = chats.value

  // 按分类过滤
  if (activeCategory.value !== 'all') {
    filtered = filtered.filter(chat => {
      switch (activeCategory.value) {
        case 'unread':
          return chat.unread_count > 0
        case 'group':
          return chat.type === 'group'
        case 'private':
          return chat.type === 'private'
        default:
          return true
      }
    })
  }

  // 按搜索关键词过滤
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(chat =>
      chat.name.toLowerCase().includes(query) ||
      chat.last_message.toLowerCase().includes(query)
    )
  }

  return filtered.sort((a, b) => 
    new Date(b.last_message_time).getTime() - new Date(a.last_message_time).getTime()
  )
})

// 格式化聊天时间
const formatChatTime = (time: string) => {
  const now = new Date()
  const messageTime = new Date(time)
  const diffMs = now.getTime() - messageTime.getTime()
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
    return formatDate(time, 'MM-DD')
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

// 选择聊天
const selectChat = (chat: any) => {
  activeChatId.value = chat.id
  
  // 标记为已读
  if (chat.unread_count > 0) {
    chat.unread_count = 0
    // TODO: 调用API标记为已读
  }
  
  // 跳转到聊天室
  router.push(`/chat/${chat.id}`)
}

// 搜索用户
const searchUsers = async (query: string) => {
  if (!query) return
  
  try {
    searchingUsers.value = true
    // TODO: 调用API搜索用户
    // 这里使用模拟数据
    const filtered = availableUsers.value.filter(user =>
      user.real_name?.toLowerCase().includes(query.toLowerCase()) ||
      user.username.toLowerCase().includes(query.toLowerCase())
    )
    availableUsers.value = filtered
  } catch (error: any) {
    console.error('搜索用户失败:', error)
    showMessage.error('搜索用户失败')
  } finally {
    searchingUsers.value = false
  }
}

// 创建聊天
const createChat = async () => {
  if (!createFormRef.value) return

  try {
    // 简单验证
    if (createForm.type === 'private' && !createForm.user_id) {
      showMessage.error('请选择要聊天的用户')
      return
    }
    if (createForm.type === 'group' && !createForm.name) {
      showMessage.error('请输入群组名称')
      return
    }
    if (createForm.type === 'group' && createForm.member_ids.length === 0) {
      showMessage.error('请选择群组成员')
      return
    }

    creating.value = true

    // TODO: 调用API创建聊天
    const newChat = {
      id: Date.now(), // 临时ID
      name: createForm.type === 'private' 
        ? availableUsers.value.find(u => u.id === createForm.user_id)?.real_name || '未知用户'
        : createForm.name,
      type: createForm.type,
      avatar: '',
      last_message: '',
      last_message_time: new Date().toISOString(),
      unread_count: 0,
      online: false,
      user_id: createForm.type === 'private' ? createForm.user_id : undefined,
      members: createForm.type === 'group' ? createForm.member_ids.map(id => ({
        id,
        name: availableUsers.value.find(u => u.id === id)?.real_name || '未知用户',
        role: availableUsers.value.find(u => u.id === id)?.role || 'resident'
      })) : undefined
    }

    chats.value.unshift(newChat)
    showMessage.success('聊天创建成功')
    showCreateChat.value = false
    
    // 选择新创建的聊天
    selectChat(newChat)
    
  } catch (error: any) {
    console.error('创建聊天失败:', error)
    showMessage.error(error.message || '创建聊天失败')
  } finally {
    creating.value = false
  }
}

// 重置创建表单
const resetCreateForm = () => {
  createForm.type = 'private'
  createForm.user_id = undefined
  createForm.name = ''
  createForm.member_ids = []
}

// 更新分类统计
const updateCategoryCount = () => {
  categories.value.forEach(category => {
    switch (category.key) {
      case 'all':
        category.count = chats.value.length
        break
      case 'unread':
        category.count = chats.value.filter(chat => chat.unread_count > 0).length
        break
      case 'group':
        category.count = chats.value.filter(chat => chat.type === 'group').length
        break
      case 'private':
        category.count = chats.value.filter(chat => chat.type === 'private').length
        break
    }
  })
}

// 监听聊天列表变化
watch(chats, updateCategoryCount, { deep: true, immediate: true })

onMounted(() => {
  // TODO: 加载聊天列表
  updateCategoryCount()
})
</script>

<style scoped>
.chat-list-page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f5f5f5;
}

.page-header {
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

.page-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.chat-content {
  flex: 1;
  display: flex;
  overflow: hidden;
}

.chat-sidebar {
  width: 320px;
  background: #fff;
  border-right: 1px solid var(--el-border-color-light);
  display: flex;
  flex-direction: column;
}

.search-box {
  padding: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.chat-categories {
  padding: 12px 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.category-btn {
  position: relative;
  height: 32px;
  padding: 0 12px;
  font-size: 12px;
}

.category-badge {
  position: absolute;
  top: -8px;
  right: -8px;
}

.chat-list {
  flex: 1;
  overflow-y: auto;
}

.chat-item {
  display: flex;
  gap: 12px;
  padding: 16px;
  cursor: pointer;
  border-bottom: 1px solid var(--el-border-color-lighter);
  transition: all 0.2s;
}

.chat-item:hover {
  background: var(--el-fill-color-light);
}

.chat-item.active {
  background: var(--el-color-primary-light-9);
  border-right: 3px solid var(--el-color-primary);
}

.chat-avatar {
  position: relative;
  flex-shrink: 0;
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

.chat-info {
  flex: 1;
  min-width: 0;
}

.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.chat-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
  font-size: 14px;
}

.chat-time {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  flex-shrink: 0;
}

.chat-preview {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.last-message {
  font-size: 13px;
  color: var(--el-text-color-regular);
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chat-badges {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.unread-badge {
  margin: 0;
}

.empty-state {
  padding: 40px 20px;
  text-align: center;
}

.chat-main {
  flex: 1;
  background: #fff;
  display: flex;
  flex-direction: column;
}

.welcome-area {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
}

.user-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 响应式 */
@media (max-width: 768px) {
  .chat-sidebar {
    width: 100%;
  }
  
  .chat-main {
    display: none;
  }
  
  .page-header {
    padding: 12px 16px;
  }
  
  .chat-categories {
    padding: 8px 16px;
  }
  
  .category-btn {
    height: 28px;
    padding: 0 8px;
    font-size: 11px;
  }
}
</style>
