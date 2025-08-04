// 编辑公告页面
<template>
  <div class="edit-announcement-page">
    <div class="page-container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-left">
          <el-button :icon="ArrowLeft" @click="goBack">返回</el-button>
          <h1 class="page-title">编辑公告</h1>
        </div>
        <div class="header-right">
          <el-button @click="saveDraft" :loading="saving">保存草稿</el-button>
          <el-button type="primary" @click="updateAnnouncement" :loading="updating">
            更新公告
          </el-button>
        </div>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="15" animated />
      </div>

      <!-- 公告表单 -->
      <el-form
        v-else-if="announcement"
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="100px"
        class="announcement-form"
      >
        <el-card class="form-card">
          <template #header>
            <div class="card-header">
              <span>基本信息</span>
              <el-tag :type="getStatusTag(announcement.status)">
                {{ getStatusName(announcement.status) }}
              </el-tag>
            </div>
          </template>
          
          <el-form-item label="公告标题" prop="title">
            <el-input
              v-model="form.title"
              placeholder="请输入公告标题"
              maxlength="100"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="公告摘要" prop="summary">
            <el-input
              v-model="form.summary"
              type="textarea"
              :rows="3"
              placeholder="请输入公告摘要（可选）"
              maxlength="200"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="公告类型" prop="type">
            <el-select v-model="form.type" placeholder="请选择公告类型">
              <el-option label="通知公告" value="notice" />
              <el-option label="紧急通知" value="urgent" />
              <el-option label="活动公告" value="activity" />
              <el-option label="维护通知" value="maintenance" />
            </el-select>
          </el-form-item>

          <el-form-item label="优先级" prop="priority">
            <el-rate
              v-model="form.priority"
              :max="5"
              show-text
              :texts="['很低', '较低', '一般', '较高', '很高']"
            />
          </el-form-item>

          <el-form-item label="是否置顶">
            <el-switch v-model="form.is_pinned" />
          </el-form-item>

          <el-form-item label="所属社区">
            <el-select 
              v-model="form.community_id" 
              placeholder="请选择社区（可选，不选择则为全部社区）"
              clearable
            >
              <el-option
                v-for="community in communities"
                :key="community.id"
                :label="community.name"
                :value="community.id"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="过期时间">
            <el-date-picker
              v-model="form.expires_at"
              type="datetime"
              placeholder="请选择过期时间（可选）"
              format="YYYY-MM-DD HH:mm:ss"
              value-format="YYYY-MM-DD HH:mm:ss"
            />
          </el-form-item>
        </el-card>

        <el-card class="form-card">
          <template #header>
            <span>公告内容</span>
          </template>
          
          <el-form-item label="公告内容" prop="content">
            <div class="editor-container">
              <el-input
                v-model="form.content"
                type="textarea"
                :rows="15"
                placeholder="请输入公告内容，支持HTML格式"
                class="content-editor"
              />
              <div class="editor-toolbar">
                <el-button size="small" @click="insertTemplate('notice')">
                  插入通知模板
                </el-button>
                <el-button size="small" @click="insertTemplate('urgent')">
                  插入紧急通知模板
                </el-button>
                <el-button size="small" @click="insertTemplate('maintenance')">
                  插入维护模板
                </el-button>
              </div>
            </div>
          </el-form-item>
        </el-card>

        <el-card class="form-card">
          <template #header>
            <span>附件和标签</span>
          </template>
          
          <el-form-item label="现有附件">
            <div v-if="existingAttachments.length > 0" class="existing-attachments">
              <div 
                v-for="(attachment, index) in existingAttachments" 
                :key="index"
                class="attachment-item"
              >
                <el-icon><Document /></el-icon>
                <span class="attachment-name">{{ getFileName(attachment) }}</span>
                <el-button 
                  type="danger" 
                  text 
                  :icon="Delete" 
                  @click="removeExistingAttachment(index)"
                >
                  删除
                </el-button>
              </div>
            </div>
            <div v-else class="no-attachments">
              暂无附件
            </div>
          </el-form-item>

          <el-form-item label="上传新附件">
            <el-upload
              v-model:file-list="fileList"
              class="upload-demo"
              drag
              :action="uploadUrl"
              :headers="uploadHeaders"
              multiple
              :on-success="handleUploadSuccess"
              :on-error="handleUploadError"
              :before-upload="beforeUpload"
            >
              <el-icon class="el-icon--upload"><upload-filled /></el-icon>
              <div class="el-upload__text">
                将文件拖到此处，或<em>点击上传</em>
              </div>
              <template #tip>
                <div class="el-upload__tip">
                  支持 jpg/png/gif/pdf/doc/docx 文件，且不超过 10MB
                </div>
              </template>
            </el-upload>
          </el-form-item>

          <el-form-item label="标签">
            <div class="tags-input">
              <el-tag
                v-for="tag in form.tags"
                :key="tag"
                closable
                @close="removeTag(tag)"
                class="tag-item"
              >
                {{ tag }}
              </el-tag>
              <el-input
                v-if="inputVisible"
                ref="InputRef"
                v-model="inputValue"
                class="tag-input"
                size="small"
                @keyup.enter="handleInputConfirm"
                @blur="handleInputConfirm"
              />
              <el-button
                v-else
                class="button-new-tag"
                size="small"
                @click="showInput"
              >
                + 添加标签
              </el-button>
            </div>
          </el-form-item>
        </el-card>

        <el-card class="form-card">
          <template #header>
            <span>版本信息</span>
          </template>
          
          <div class="version-info">
            <el-descriptions :column="2" border>
              <el-descriptions-item label="创建时间">
                {{ formatDate(announcement.created_at) }}
              </el-descriptions-item>
              <el-descriptions-item label="最后更新">
                {{ formatDate(announcement.updated_at) }}
              </el-descriptions-item>
              <el-descriptions-item label="创建人">
                {{ announcement.publisher?.real_name || announcement.publisher?.username }}
              </el-descriptions-item>
              <el-descriptions-item label="浏览量">
                {{ announcement.view_count }}
              </el-descriptions-item>
            </el-descriptions>
          </div>
        </el-card>
      </el-form>

      <!-- 错误状态 -->
      <div v-else class="error-container">
        <el-result 
          icon="error" 
          title="公告不存在" 
          sub-title="您要编辑的公告可能已被删除或不存在"
        >
          <template #extra>
            <el-button type="primary" @click="goBack">返回列表</el-button>
          </template>
        </el-result>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, nextTick, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElForm, ElInput } from 'element-plus'
import { ArrowLeft, UploadFilled, Document, Delete } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { getToken } from '@/utils/auth'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'
import type { Announcement } from '@/types/announcement'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// 表单引用
const formRef = ref<InstanceType<typeof ElForm>>()
const InputRef = ref<InstanceType<typeof ElInput>>()

// 加载状态
const loading = ref(true)
const saving = ref(false)
const updating = ref(false)

// 公告数据
const announcement = ref<Announcement | null>(null)

// 表单数据
const form = reactive({
  title: '',
  summary: '',
  content: '',
  type: 'notice',
  priority: 3,
  is_pinned: false,
  community_id: undefined as number | undefined,
  attachments: [] as string[],
  tags: [] as string[],
  expires_at: ''
})

// 现有附件
const existingAttachments = ref<string[]>([])

// 文件列表
const fileList = ref([])

// 标签输入
const inputVisible = ref(false)
const inputValue = ref('')

// 社区列表
const communities = ref([
  { id: 1, name: '阳光花园' },
  { id: 2, name: '绿城小区' },
  { id: 3, name: '华府世家' }
])

// 上传配置
const uploadUrl = ref('/api/upload/attachments')
const uploadHeaders = ref({
  Authorization: `Bearer ${getToken()}`
})

// 表单验证规则
const rules = {
  title: [
    { required: true, message: '请输入公告标题', trigger: 'blur' },
    { min: 5, max: 100, message: '标题长度在 5 到 100 个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择公告类型', trigger: 'change' }
  ],
  content: [
    { required: true, message: '请输入公告内容', trigger: 'blur' },
    { min: 10, message: '内容至少需要 10 个字符', trigger: 'blur' }
  ]
}

// 获取状态标签颜色
const getStatusTag = (status: string) => {
  const tagMap: Record<string, string> = {
    published: 'success',
    draft: 'info',
    archived: 'warning'
  }
  return tagMap[status] || ''
}

// 获取状态名称
const getStatusName = (status: string) => {
  const nameMap: Record<string, string> = {
    published: '已发布',
    draft: '草稿',
    archived: '已归档'
  }
  return nameMap[status] || status
}

// 获取文件名
const getFileName = (url: string) => {
  return url.split('/').pop() || '未知文件'
}

// 返回上一页
const goBack = () => {
  router.back()
}

// 插入模板
const insertTemplate = (type: string) => {
  const templates: Record<string, string> = {
    notice: `
      <h3>通知内容</h3>
      <p>尊敬的业主朋友们：</p>
      <p>现将相关事宜通知如下：</p>
      <p>1. 具体事项描述</p>
      <p>2. 注意事项</p>
      <p>3. 联系方式</p>
      <p>特此通知。</p>
      <p style="text-align: right;">物业管理处<br/>${formatDate(new Date().toISOString())}</p>
    `,
    urgent: `
      <h3>紧急通知</h3>
      <p><strong>紧急情况：</strong></p>
      <p>具体情况描述...</p>
      <p><strong>处理措施：</strong></p>
      <p>1. 应急措施</p>
      <p>2. 注意事项</p>
      <p><strong>联系电话：</strong>400-123-4567（24小时）</p>
      <p style="color: red;">请各位业主配合相关工作，感谢理解！</p>
    `,
    maintenance: `
      <h3>维护通知</h3>
      <p>尊敬的业主：</p>
      <p><strong>维护项目：</strong>具体维护内容</p>
      <p><strong>维护时间：</strong>具体时间安排</p>
      <p><strong>影响范围：</strong>受影响区域</p>
      <p><strong>注意事项：</strong></p>
      <ul>
        <li>维护期间可能造成的不便</li>
        <li>需要业主配合的事项</li>
      </ul>
      <p>给您带来的不便，敬请谅解！</p>
    `
  }
  
  form.content = templates[type] || ''
}

// 移除现有附件
const removeExistingAttachment = (index: number) => {
  existingAttachments.value.splice(index, 1)
}

// 文件上传成功
const handleUploadSuccess = (response: any, file: any) => {
  if (response.code === 200) {
    form.attachments.push(response.data.url)
    showMessage.success('文件上传成功')
  } else {
    showMessage.error(response.message || '文件上传失败')
  }
}

// 文件上传失败
const handleUploadError = (error: any) => {
  console.error('文件上传失败:', error)
  showMessage.error('文件上传失败')
}

// 上传前检查
const beforeUpload = (file: File) => {
  const allowedTypes = ['image/jpeg', 'image/png', 'image/gif', 'application/pdf', 'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document']
  const isAllowedType = allowedTypes.includes(file.type)
  const isLt10M = file.size / 1024 / 1024 < 10

  if (!isAllowedType) {
    showMessage.error('只能上传 JPG/PNG/GIF/PDF/DOC/DOCX 格式的文件!')
    return false
  }
  if (!isLt10M) {
    showMessage.error('文件大小不能超过 10MB!')
    return false
  }
  return true
}

// 显示标签输入框
const showInput = () => {
  inputVisible.value = true
  nextTick(() => {
    InputRef.value?.input?.focus()
  })
}

// 确认输入标签
const handleInputConfirm = () => {
  if (inputValue.value && !form.tags.includes(inputValue.value)) {
    form.tags.push(inputValue.value)
  }
  inputVisible.value = false
  inputValue.value = ''
}

// 移除标签
const removeTag = (tag: string) => {
  const index = form.tags.indexOf(tag)
  if (index > -1) {
    form.tags.splice(index, 1)
  }
}

// 保存草稿
const saveDraft = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
    saving.value = true

    // TODO: 调用API保存草稿
    const data = {
      ...form,
      attachments: [...existingAttachments.value, ...form.attachments],
      status: 'draft'
    }
    
    showMessage.success('草稿保存成功')
    
  } catch (error: any) {
    console.error('保存草稿失败:', error)
    if (error.message) {
      showMessage.error(error.message)
    }
  } finally {
    saving.value = false
  }
}

// 更新公告
const updateAnnouncement = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
    updating.value = true

    // TODO: 调用API更新公告
    const data = {
      ...form,
      attachments: [...existingAttachments.value, ...form.attachments]
    }
    
    showMessage.success('公告更新成功')
    router.push('/announcements')
    
  } catch (error: any) {
    console.error('更新公告失败:', error)
    if (error.message) {
      showMessage.error(error.message)
    }
  } finally {
    updating.value = false
  }
}

// 加载公告详情
const loadAnnouncement = async () => {
  try {
    loading.value = true
    const id = parseInt(route.params.id as string)
    
    // TODO: 调用API获取公告详情
    // 模拟数据
    announcement.value = {
      id: 1,
      title: '春节放假通知',
      content: `
        <h3>通知内容</h3>
        <p>尊敬的业主朋友们：</p>
        <p>根据国家法定节假日安排，结合我司实际情况，现将2024年春节放假安排通知如下：</p>
        <p>放假时间：2024年2月9日（除夕）至2024年2月17日（正月初八），共9天。</p>
        <p>特此通知。</p>
      `,
      summary: '2024年春节放假通知',
      type: 'notice',
      status: 'published',
      priority: 3,
      is_pinned: true,
      view_count: 1234,
      publisher_id: 1,
      community_id: 1,
      attachments: [
        '/uploads/attachments/holiday-schedule.pdf'
      ],
      tags: ['放假通知', '春节'],
      expires_at: '2024-02-20 23:59:59',
      published_at: '2024-01-15T08:00:00Z',
      created_at: '2024-01-15T08:00:00Z',
      updated_at: '2024-01-15T08:00:00Z',
      publisher: {
        id: 1,
        username: 'admin',
        real_name: '物业管理员',
        role: 'admin'
      }
    } as Announcement
    
    // 填充表单数据
    Object.assign(form, {
      title: announcement.value.title,
      summary: announcement.value.summary || '',
      content: announcement.value.content,
      type: announcement.value.type,
      priority: announcement.value.priority,
      is_pinned: announcement.value.is_pinned,
      community_id: announcement.value.community_id,
      tags: [...(announcement.value.tags || [])],
      expires_at: announcement.value.expires_at || '',
      attachments: []
    })
    
    // 设置现有附件
    existingAttachments.value = [...(announcement.value.attachments || [])]
    
  } catch (error: any) {
    console.error('加载公告详情失败:', error)
    showMessage.error(error.message || '加载公告详情失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadAnnouncement()
})
</script>

<style scoped>
.edit-announcement-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.page-container {
  max-width: 1000px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  background: #fff;
  padding: 20px 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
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

.header-right {
  display: flex;
  gap: 12px;
}

.loading-container,
.error-container {
  background: #fff;
  border-radius: 8px;
  padding: 40px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.announcement-form {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.form-card {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.editor-container {
  position: relative;
}

.content-editor {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

.editor-toolbar {
  margin-top: 12px;
  display: flex;
  gap: 8px;
}

.existing-attachments {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
}

.attachment-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: var(--el-fill-color-lighter);
  border-radius: 4px;
}

.attachment-name {
  flex: 1;
  font-size: 14px;
  color: var(--el-text-color-primary);
}

.no-attachments {
  color: var(--el-text-color-placeholder);
  font-size: 14px;
  padding: 16px 0;
  text-align: center;
}

.tags-input {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.tag-item {
  margin: 0;
}

.tag-input {
  width: 120px;
}

.button-new-tag {
  height: 24px;
  line-height: 22px;
  border-style: dashed;
}

.version-info {
  padding: 16px 0;
}

/* 响应式 */
@media (max-width: 768px) {
  .edit-announcement-page {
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
  
  .tags-input {
    flex-direction: column;
    align-items: stretch;
  }
  
  .existing-attachments {
    gap: 12px;
  }
  
  .attachment-item {
    flex-wrap: wrap;
  }
}
</style>
