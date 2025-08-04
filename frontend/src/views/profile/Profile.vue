// 个人中心页面
<template>
  <div class="profile-page">
    <!-- 个人信息卡片 -->
    <el-card class="profile-card">
      <template #header>
        <div class="card-header">
          <span>个人信息</span>
          <el-button 
            v-if="!editing" 
            type="primary" 
            @click="startEdit"
          >
            编辑资料
          </el-button>
          <div v-else class="edit-actions">
            <el-button @click="cancelEdit">取消</el-button>
            <el-button 
              type="primary" 
              @click="saveProfile"
              :loading="saving"
            >
              保存
            </el-button>
          </div>
        </div>
      </template>
      
      <div class="profile-content">
        <div class="avatar-section">
          <div class="avatar-wrapper">
            <el-avatar :size="120" :src="form.avatar">
              <el-icon><User /></el-icon>
            </el-avatar>
            <div v-if="editing" class="avatar-overlay">
              <el-upload
                :action="uploadUrl"
                :headers="uploadHeaders"
                :show-file-list="false"
                accept="image/*"
                :before-upload="beforeAvatarUpload"
                :on-success="handleAvatarSuccess"
                :on-error="handleUploadError"
              >
                <el-button type="primary" size="small" circle>
                  <el-icon><Camera /></el-icon>
                </el-button>
              </el-upload>
            </div>
          </div>
          <div class="user-basic">
            <h2 class="username">{{ userInfo?.real_name || userInfo?.username }}</h2>
            <el-tag :type="getRoleTag(userInfo?.role)" size="large">
              {{ getRoleLabel(userInfo?.role) }}
            </el-tag>
          </div>
        </div>
        
        <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          label-width="120px"
          class="profile-form"
          :disabled="!editing"
        >
          <el-row :gutter="24">
            <el-col :span="12">
              <el-form-item label="真实姓名" prop="real_name">
                <el-input v-model="form.real_name" placeholder="请输入真实姓名" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="用户名" prop="username">
                <el-input v-model="form.username" placeholder="请输入用户名" disabled />
              </el-form-item>
            </el-col>
          </el-row>
          
          <el-row :gutter="24">
            <el-col :span="12">
              <el-form-item label="手机号码" prop="phone">
                <el-input v-model="form.phone" placeholder="请输入手机号码" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="邮箱地址" prop="email">
                <el-input v-model="form.email" placeholder="请输入邮箱地址" />
              </el-form-item>
            </el-col>
          </el-row>
          
          <el-row :gutter="24">
            <el-col :span="12">
              <el-form-item label="性别">
                <el-radio-group v-model="form.gender">
                  <el-radio label="male">男</el-radio>
                  <el-radio label="female">女</el-radio>
                  <el-radio label="other">其他</el-radio>
                </el-radio-group>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="出生日期">
                <el-date-picker
                  v-model="form.birth_date"
                  type="date"
                  placeholder="请选择出生日期"
                  format="YYYY-MM-DD"
                  value-format="YYYY-MM-DD"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
          </el-row>
          
          <el-form-item label="所在社区">
            <el-select v-model="form.community_id" placeholder="请选择所在社区" style="width: 100%">
              <el-option
                v-for="community in communities"
                :key="community.id"
                :label="community.name"
                :value="community.id"
              />
            </el-select>
          </el-form-item>
          
          <el-form-item label="详细地址">
            <el-input
              v-model="form.address"
              type="textarea"
              :rows="2"
              placeholder="请输入详细地址"
            />
          </el-form-item>
          
          <el-form-item label="个人简介">
            <el-input
              v-model="form.bio"
              type="textarea"
              :rows="3"
              placeholder="请输入个人简介"
              maxlength="200"
              show-word-limit
            />
          </el-form-item>
        </el-form>
      </div>
    </el-card>

    <!-- 安全设置 -->
    <el-card class="security-card">
      <template #header>
        <span>安全设置</span>
      </template>
      
      <div class="security-items">
        <div class="security-item">
          <div class="item-info">
            <div class="item-title">登录密码</div>
            <div class="item-desc">定期更换密码可以提高账户安全性</div>
          </div>
          <el-button type="primary" text @click="showChangePassword = true">
            修改密码
          </el-button>
        </div>
        
        <div class="security-item">
          <div class="item-info">
            <div class="item-title">手机绑定</div>
            <div class="item-desc">
              {{ form.phone ? `已绑定手机：${hidePhone(form.phone)}` : '未绑定手机' }}
            </div>
          </div>
          <el-button type="primary" text @click="showBindPhone = true">
            {{ form.phone ? '更换手机' : '绑定手机' }}
          </el-button>
        </div>
        
        <div class="security-item">
          <div class="item-info">
            <div class="item-title">邮箱绑定</div>
            <div class="item-desc">
              {{ form.email ? `已绑定邮箱：${hideEmail(form.email)}` : '未绑定邮箱' }}
            </div>
          </div>
          <el-button type="primary" text @click="showBindEmail = true">
            {{ form.email ? '更换邮箱' : '绑定邮箱' }}
          </el-button>
        </div>
      </div>
    </el-card>

    <!-- 账户统计 -->
    <el-card class="stats-card">
      <template #header>
        <span>账户统计</span>
      </template>
      
      <el-row :gutter="16">
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ stats.workOrders }}</div>
            <div class="stat-label">提交工单</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ stats.announcements }}</div>
            <div class="stat-label">查看公告</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ stats.chatMessages }}</div>
            <div class="stat-label">聊天消息</div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-item">
            <div class="stat-number">{{ stats.loginDays }}</div>
            <div class="stat-label">登录天数</div>
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 最近活动 -->
    <el-card class="activity-card">
      <template #header>
        <span>最近活动</span>
      </template>
      
      <el-timeline>
        <el-timeline-item
          v-for="activity in recentActivities"
          :key="activity.id"
          :timestamp="formatDate(activity.created_at)"
          placement="top"
          :type="getActivityType(activity.type)"
        >
          <div class="activity-content">
            <div class="activity-title">{{ activity.title }}</div>
            <div class="activity-desc">{{ activity.description }}</div>
          </div>
        </el-timeline-item>
      </el-timeline>
    </el-card>

    <!-- 修改密码对话框 -->
    <el-dialog
      v-model="showChangePassword"
      title="修改密码"
      width="500px"
    >
      <el-form
        ref="passwordFormRef"
        :model="passwordForm"
        :rules="passwordRules"
        label-width="100px"
      >
        <el-form-item label="当前密码" prop="oldPassword">
          <el-input
            v-model="passwordForm.oldPassword"
            type="password"
            placeholder="请输入当前密码"
            show-password
          />
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input
            v-model="passwordForm.newPassword"
            type="password"
            placeholder="请输入新密码"
            show-password
          />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input
            v-model="passwordForm.confirmPassword"
            type="password"
            placeholder="请再次输入新密码"
            show-password
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showChangePassword = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="changePassword"
          :loading="changingPassword"
        >
          确定修改
        </el-button>
      </template>
    </el-dialog>

    <!-- 绑定手机对话框 -->
    <el-dialog
      v-model="showBindPhone"
      :title="form.phone ? '更换手机' : '绑定手机'"
      width="500px"
    >
      <el-form
        ref="phoneFormRef"
        :model="phoneForm"
        :rules="phoneRules"
        label-width="100px"
      >
        <el-form-item label="手机号码" prop="phone">
          <el-input
            v-model="phoneForm.phone"
            placeholder="请输入手机号码"
            maxlength="11"
          />
        </el-form-item>
        <el-form-item label="验证码" prop="code">
          <div class="verification-wrapper">
            <el-input
              v-model="phoneForm.code"
              placeholder="请输入验证码"
              maxlength="6"
            />
            <el-button
              :disabled="!phoneForm.phone || countdown > 0"
              @click="sendPhoneCode"
              :loading="sendingCode"
            >
              {{ countdown > 0 ? `${countdown}s` : '发送验证码' }}
            </el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBindPhone = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="bindPhone"
          :loading="bindingPhone"
        >
          确定绑定
        </el-button>
      </template>
    </el-dialog>

    <!-- 绑定邮箱对话框 -->
    <el-dialog
      v-model="showBindEmail"
      :title="form.email ? '更换邮箱' : '绑定邮箱'"
      width="500px"
    >
      <el-form
        ref="emailFormRef"
        :model="emailForm"
        :rules="emailRules"
        label-width="100px"
      >
        <el-form-item label="邮箱地址" prop="email">
          <el-input
            v-model="emailForm.email"
            placeholder="请输入邮箱地址"
          />
        </el-form-item>
        <el-form-item label="验证码" prop="code">
          <div class="verification-wrapper">
            <el-input
              v-model="emailForm.code"
              placeholder="请输入验证码"
              maxlength="6"
            />
            <el-button
              :disabled="!emailForm.email || countdown > 0"
              @click="sendEmailCode"
              :loading="sendingCode"
            >
              {{ countdown > 0 ? `${countdown}s` : '发送验证码' }}
            </el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBindEmail = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="bindEmail"
          :loading="bindingEmail"
        >
          确定绑定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElForm } from 'element-plus'
import { User, Camera } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { getToken } from '@/utils/auth'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'

const userStore = useUserStore()

// 表单引用
const formRef = ref<InstanceType<typeof ElForm>>()
const passwordFormRef = ref<InstanceType<typeof ElForm>>()
const phoneFormRef = ref<InstanceType<typeof ElForm>>()
const emailFormRef = ref<InstanceType<typeof ElForm>>()

// 状态
const editing = ref(false)
const saving = ref(false)
const changingPassword = ref(false)
const bindingPhone = ref(false)
const bindingEmail = ref(false)
const sendingCode = ref(false)
const countdown = ref(0)

// 对话框显示状态
const showChangePassword = ref(false)
const showBindPhone = ref(false)
const showBindEmail = ref(false)

// 用户信息
const userInfo = computed(() => userStore.userInfo)

// 上传配置
const uploadUrl = ref('/api/upload/avatar')
const uploadHeaders = ref({
  Authorization: `Bearer ${getToken()}`
})

// 表单数据
const form = reactive({
  avatar: '',
  real_name: '',
  username: '',
  phone: '',
  email: '',
  gender: '',
  birth_date: '',
  community_id: undefined as number | undefined,
  address: '',
  bio: ''
})

// 原始数据（用于取消编辑时恢复）
const originalForm = reactive({ ...form })

// 社区列表
const communities = ref([
  { id: 1, name: '阳光花园' },
  { id: 2, name: '绿城小区' },
  { id: 3, name: '华府世家' }
])

// 统计数据
const stats = ref({
  workOrders: 5,
  announcements: 23,
  chatMessages: 128,
  loginDays: 45
})

// 最近活动
const recentActivities = ref([
  {
    id: 1,
    type: 'work_order',
    title: '提交工单',
    description: '提交了工单"卫生间水龙头漏水"',
    created_at: '2024-01-15T14:30:00Z'
  },
  {
    id: 2,
    type: 'announcement',
    title: '查看公告',
    description: '查看了公告"春节放假通知"',
    created_at: '2024-01-15T10:00:00Z'
  },
  {
    id: 3,
    type: 'login',
    title: '登录系统',
    description: '登录了智慧物业管理系统',
    created_at: '2024-01-15T08:00:00Z'
  }
])

// 修改密码表单
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

// 绑定手机表单
const phoneForm = reactive({
  phone: '',
  code: ''
})

// 绑定邮箱表单
const emailForm = reactive({
  email: '',
  code: ''
})

// 表单验证规则
const rules = {
  real_name: [
    { required: true, message: '请输入真实姓名', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  email: [
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ]
}

// 密码验证规则
const passwordRules = {
  oldPassword: [
    { required: true, message: '请输入当前密码', trigger: 'blur' }
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 8, message: '密码长度至少8位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (rule: any, value: string, callback: Function) => {
        if (value !== passwordForm.newPassword) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 手机验证规则
const phoneRules = {
  phone: [
    { required: true, message: '请输入手机号码', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入验证码', trigger: 'blur' }
  ]
}

// 邮箱验证规则
const emailRules = {
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入验证码', trigger: 'blur' }
  ]
}

// 获取角色标签
const getRoleTag = (role: string) => {
  const tagMap: Record<string, string> = {
    admin: 'danger',
    manager: 'warning',
    staff: 'primary',
    resident: 'success'
  }
  return tagMap[role] || ''
}

// 获取角色标签
const getRoleLabel = (role: string) => {
  const labelMap: Record<string, string> = {
    admin: '系统管理员',
    manager: '物业经理',
    staff: '物业员工',
    resident: '业主'
  }
  return labelMap[role] || role
}

// 获取活动类型
const getActivityType = (type: string) => {
  const typeMap: Record<string, string> = {
    work_order: 'primary',
    announcement: 'success',
    login: 'info'
  }
  return typeMap[type] || ''
}

// 隐藏手机号码
const hidePhone = (phone: string) => {
  if (!phone) return ''
  return phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')
}

// 隐藏邮箱
const hideEmail = (email: string) => {
  if (!email) return ''
  const [name, domain] = email.split('@')
  const hiddenName = name.length > 2 
    ? name.substring(0, 2) + '*'.repeat(name.length - 2)
    : name
  return `${hiddenName}@${domain}`
}

// 开始编辑
const startEdit = () => {
  editing.value = true
  Object.assign(originalForm, form)
}

// 取消编辑
const cancelEdit = () => {
  editing.value = false
  Object.assign(form, originalForm)
}

// 保存个人资料
const saveProfile = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
    saving.value = true

    // TODO: 调用API保存个人资料
    showMessage.success('个人资料保存成功')
    editing.value = false
    
    // 更新用户信息到store
    await userStore.getUserInfo()
    
  } catch (error: any) {
    console.error('保存个人资料失败:', error)
    if (error.message) {
      showMessage.error(error.message)
    }
  } finally {
    saving.value = false
  }
}

// 头像上传前检查
const beforeAvatarUpload = (file: File) => {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2

  if (!isImage) {
    showMessage.error('只能上传图片格式的文件!')
    return false
  }
  if (!isLt2M) {
    showMessage.error('图片大小不能超过 2MB!')
    return false
  }
  return true
}

// 头像上传成功
const handleAvatarSuccess = (response: any) => {
  if (response.code === 200) {
    form.avatar = response.data.url
    showMessage.success('头像上传成功')
  } else {
    showMessage.error(response.message || '头像上传失败')
  }
}

// 上传失败
const handleUploadError = (error: any) => {
  console.error('上传失败:', error)
  showMessage.error('上传失败')
}

// 修改密码
const changePassword = async () => {
  if (!passwordFormRef.value) return

  try {
    await passwordFormRef.value.validate()
    changingPassword.value = true

    // TODO: 调用API修改密码
    showMessage.success('密码修改成功')
    showChangePassword.value = false
    
    // 重置表单
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
    
  } catch (error: any) {
    console.error('修改密码失败:', error)
    showMessage.error(error.message || '修改密码失败')
  } finally {
    changingPassword.value = false
  }
}

// 发送手机验证码
const sendPhoneCode = async () => {
  if (!phoneForm.phone || !/^1[3-9]\d{9}$/.test(phoneForm.phone)) {
    showMessage.error('请输入正确的手机号码')
    return
  }
  
  try {
    sendingCode.value = true
    
    // TODO: 调用API发送手机验证码
    showMessage.success('验证码已发送')
    
    // 开始倒计时
    countdown.value = 60
    const timer = setInterval(() => {
      countdown.value--
      if (countdown.value <= 0) {
        clearInterval(timer)
      }
    }, 1000)
    
  } catch (error: any) {
    console.error('发送验证码失败:', error)
    showMessage.error('发送验证码失败')
  } finally {
    sendingCode.value = false
  }
}

// 绑定手机
const bindPhone = async () => {
  if (!phoneFormRef.value) return

  try {
    await phoneFormRef.value.validate()
    bindingPhone.value = true

    // TODO: 调用API绑定手机
    form.phone = phoneForm.phone
    showMessage.success('手机绑定成功')
    showBindPhone.value = false
    
    // 重置表单
    phoneForm.phone = ''
    phoneForm.code = ''
    
  } catch (error: any) {
    console.error('绑定手机失败:', error)
    showMessage.error(error.message || '绑定手机失败')
  } finally {
    bindingPhone.value = false
  }
}

// 发送邮箱验证码
const sendEmailCode = async () => {
  if (!emailForm.email || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(emailForm.email)) {
    showMessage.error('请输入正确的邮箱地址')
    return
  }
  
  try {
    sendingCode.value = true
    
    // TODO: 调用API发送邮箱验证码
    showMessage.success('验证码已发送')
    
    // 开始倒计时
    countdown.value = 60
    const timer = setInterval(() => {
      countdown.value--
      if (countdown.value <= 0) {
        clearInterval(timer)
      }
    }, 1000)
    
  } catch (error: any) {
    console.error('发送验证码失败:', error)
    showMessage.error('发送验证码失败')
  } finally {
    sendingCode.value = false
  }
}

// 绑定邮箱
const bindEmail = async () => {
  if (!emailFormRef.value) return

  try {
    await emailFormRef.value.validate()
    bindingEmail.value = true

    // TODO: 调用API绑定邮箱
    form.email = emailForm.email
    showMessage.success('邮箱绑定成功')
    showBindEmail.value = false
    
    // 重置表单
    emailForm.email = ''
    emailForm.code = ''
    
  } catch (error: any) {
    console.error('绑定邮箱失败:', error)
    showMessage.error(error.message || '绑定邮箱失败')
  } finally {
    bindingEmail.value = false
  }
}

// 初始化表单数据
const initForm = () => {
  if (userInfo.value) {
    Object.assign(form, {
      avatar: userInfo.value.avatar || '',
      real_name: userInfo.value.real_name || '',
      username: userInfo.value.username || '',
      phone: userInfo.value.phone || '',
      email: userInfo.value.email || '',
      gender: userInfo.value.gender || '',
      birth_date: userInfo.value.birth_date || '',
      community_id: userInfo.value.community_id,
      address: userInfo.value.address || '',
      bio: userInfo.value.bio || ''
    })
  }
}

onMounted(() => {
  initForm()
})
</script>

<style scoped>
.profile-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.profile-card,
.security-card,
.stats-card,
.activity-card {
  margin-bottom: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.edit-actions {
  display: flex;
  gap: 8px;
}

.profile-content {
  padding: 20px 0;
}

.avatar-section {
  display: flex;
  align-items: center;
  gap: 24px;
  margin-bottom: 40px;
  padding-bottom: 40px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.avatar-wrapper {
  position: relative;
}

.avatar-overlay {
  position: absolute;
  bottom: 0;
  right: 0;
}

.user-basic {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.username {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.profile-form {
  max-width: 800px;
}

.security-items {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.security-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.item-title {
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin-bottom: 4px;
}

.item-desc {
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.stat-item {
  text-align: center;
  padding: 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 8px;
  color: #fff;
  transition: transform 0.3s;
}

.stat-item:hover {
  transform: translateY(-2px);
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  line-height: 1;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  opacity: 0.9;
}

.activity-content {
  padding: 8px 0;
}

.activity-title {
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin-bottom: 4px;
}

.activity-desc {
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.verification-wrapper {
  display: flex;
  gap: 12px;
}

.verification-wrapper .el-input {
  flex: 1;
}

/* 响应式 */
@media (max-width: 768px) {
  .profile-page {
    padding: 16px;
  }
  
  .avatar-section {
    flex-direction: column;
    text-align: center;
    gap: 16px;
  }
  
  .profile-form .el-row {
    --el-row-gutter: 0;
  }
  
  .profile-form .el-col {
    width: 100%;
  }
  
  .security-item {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }
  
  .verification-wrapper {
    flex-direction: column;
  }
  
  .stats-card .el-row {
    --el-row-gutter: 8px;
  }
  
  .stat-item {
    padding: 16px 12px;
  }
  
  .stat-number {
    font-size: 24px;
  }
}
</style>
