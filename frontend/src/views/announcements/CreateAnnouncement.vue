// 创建公告页面
<template>
  <div class="create-announcement-page">
    <div class="page-container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-left">
          <el-button :icon="ArrowLeft" @click="goBack">返回</el-button>
          <h1 class="page-title">发布公告</h1>
        </div>
        <div class="header-right">
          <el-button @click="saveDraft" :loading="saving">保存草稿</el-button>
          <el-button type="primary" @click="publishAnnouncement" :loading="publishing">
            发布公告
          </el-button>
        </div>
      </div>

      <!-- 公告表单 -->
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="100px"
        class="announcement-form"
      >
        <el-card class="form-card">
          <template #header>
            <span>基本信息</span>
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
              <!-- 这里可以集成富文本编辑器，如 TinyMCE 或 Quill -->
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
          
          <el-form-item label="附件上传">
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
            <span>预览</span>
          </template>
          
          <div class="preview-section">
            <div class="preview-header">
              <div class="preview-title">{{ form.title || '公告标题' }}</div>
              <div class="preview-meta">
                <el-tag :type="getTypeTag(form.type)">
                  {{ getTypeName(form.type) }}
                </el-tag>
                <span class="preview-author">{{ userStore.userInfo?.real_name || userStore.userInfo?.username }}</span>
                <span class="preview-date">{{ formatDate(new Date().toISOString()) }}</span>
              </div>
            </div>
            <div class="preview-content" v-html="form.content || '公告内容预览'"></div>
          </div>
        </el-card>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, nextTick, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElForm, ElInput, ElMessage } from 'element-plus'
import { ArrowLeft, UploadFilled } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { getToken } from '@/utils/auth'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'

const router = useRouter()
const userStore = useUserStore()

// 表单引用
const formRef = ref<InstanceType<typeof ElForm>>()
const InputRef = ref<InstanceType<typeof ElInput>>()

// 加载状态
const saving = ref(false)
const publishing = ref(false)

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

// 获取类型标签颜色
const getTypeTag = (type: string) => {
  const tagMap: Record<string, string> = {
    notice: '',
    urgent: 'danger',
    activity: 'success',
    maintenance: 'warning'
  }
  return tagMap[type] || ''
}

// 获取类型名称
const getTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    notice: '通知',
    urgent: '紧急',
    activity: '活动',
    maintenance: '维护'
  }
  return nameMap[type] || type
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
      status: 'draft'
    }
    
    showMessage.success('草稿保存成功')
    router.push('/announcements')
    
  } catch (error: any) {
    console.error('保存草稿失败:', error)
    if (error.message) {
      showMessage.error(error.message)
    }
  } finally {
    saving.value = false
  }
}

// 发布公告
const publishAnnouncement = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
    publishing.value = true

    // TODO: 调用API发布公告
    const data = {
      ...form,
      status: 'published'
    }
    
    showMessage.success('公告发布成功')
    router.push('/announcements')
    
  } catch (error: any) {
    console.error('发布公告失败:', error)
    if (error.message) {
      showMessage.error(error.message)
    }
  } finally {
    publishing.value = false
  }
}

onMounted(() => {
  // 初始化编辑器或其他操作
})
</script>

<style scoped>
.create-announcement-page {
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

.announcement-form {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.form-card {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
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

.preview-section {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  overflow: hidden;
}

.preview-header {
  background: var(--el-fill-color-lighter);
  padding: 16px 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.preview-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin-bottom: 8px;
}

.preview-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.preview-content {
  padding: 20px;
  min-height: 200px;
  background: #fff;
  font-size: 15px;
  line-height: 1.6;
}

.preview-content h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 16px 0 12px 0;
  color: var(--el-text-color-primary);
}

.preview-content p {
  margin-bottom: 12px;
}

.preview-content ul,
.preview-content ol {
  margin-bottom: 12px;
  padding-left: 20px;
}

.preview-content li {
  margin-bottom: 6px;
}

/* 响应式 */
@media (max-width: 768px) {
  .create-announcement-page {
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
  
  .preview-content {
    padding: 16px;
  }
}
</style>
