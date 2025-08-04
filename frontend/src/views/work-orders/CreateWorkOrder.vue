// 创建工单页面
<template>
  <div class="create-work-order-page">
    <div class="page-container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-left">
          <el-button :icon="ArrowLeft" @click="goBack">返回</el-button>
          <h1 class="page-title">创建工单</h1>
        </div>
        <div class="header-right">
          <el-button @click="saveDraft" :loading="saving">保存草稿</el-button>
          <el-button type="primary" @click="submitWorkOrder" :loading="submitting">
            提交工单
          </el-button>
        </div>
      </div>

      <!-- 工单表单 -->
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="100px"
        class="work-order-form"
      >
        <el-card class="form-card">
          <template #header>
            <span>基本信息</span>
          </template>
          
          <el-form-item label="工单标题" prop="title">
            <el-input
              v-model="form.title"
              placeholder="请简要描述问题"
              maxlength="100"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="工单分类" prop="category">
            <el-select v-model="form.category" placeholder="请选择工单分类">
              <el-option label="维修" value="repair" />
              <el-option label="投诉" value="complaint" />
              <el-option label="建议" value="suggestion" />
              <el-option label="咨询" value="inquiry" />
              <el-option label="其他" value="other" />
            </el-select>
          </el-form-item>

          <el-form-item label="优先级" prop="priority">
            <el-radio-group v-model="form.priority">
              <el-radio label="low">
                <el-tag type="info" size="small">低</el-tag>
              </el-radio>
              <el-radio label="medium">
                <el-tag size="small">中</el-tag>
              </el-radio>
              <el-radio label="high">
                <el-tag type="warning" size="small">高</el-tag>
              </el-radio>
              <el-radio label="urgent">
                <el-tag type="danger" size="small">紧急</el-tag>
              </el-radio>
            </el-radio-group>
          </el-form-item>

          <el-form-item label="联系方式" prop="contact">
            <el-input
              v-model="form.contact"
              placeholder="请输入联系电话"
              maxlength="20"
            />
          </el-form-item>

          <el-form-item label="期望完成时间">
            <el-date-picker
              v-model="form.expected_completion_date"
              type="datetime"
              placeholder="请选择期望完成时间（可选）"
              format="YYYY-MM-DD HH:mm"
              value-format="YYYY-MM-DD HH:mm:ss"
            />
          </el-form-item>
        </el-card>

        <el-card class="form-card">
          <template #header>
            <span>详细描述</span>
          </template>
          
          <el-form-item label="问题描述" prop="description">
            <el-input
              v-model="form.description"
              type="textarea"
              :rows="6"
              placeholder="请详细描述问题情况、发生位置、时间等信息"
              maxlength="1000"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="位置信息">
            <el-row :gutter="16">
              <el-col :span="8">
                <el-select v-model="form.building" placeholder="选择楼栋" clearable>
                  <el-option label="A栋" value="A" />
                  <el-option label="B栋" value="B" />
                  <el-option label="C栋" value="C" />
                  <el-option label="D栋" value="D" />
                </el-select>
              </el-col>
              <el-col :span="8">
                <el-input
                  v-model="form.unit"
                  placeholder="单元号（如：1单元）"
                  clearable
                />
              </el-col>
              <el-col :span="8">
                <el-input
                  v-model="form.room"
                  placeholder="房间号（如：101）"
                  clearable
                />
              </el-col>
            </el-row>
          </el-form-item>

          <el-form-item label="详细地址">
            <el-input
              v-model="form.location"
              placeholder="具体位置描述（如：客厅、卧室、厨房等）"
              clearable
            />
          </el-form-item>
        </el-card>

        <el-card class="form-card">
          <template #header>
            <span>附件上传</span>
          </template>
          
          <el-form-item label="上传图片">
            <el-upload
              v-model:file-list="imageList"
              class="upload-demo"
              :action="uploadUrl"
              :headers="uploadHeaders"
              list-type="picture-card"
              accept="image/*"
              multiple
              :limit="5"
              :on-success="handleImageSuccess"
              :on-error="handleUploadError"
              :before-upload="beforeImageUpload"
            >
              <el-icon><Plus /></el-icon>
              <template #tip>
                <div class="el-upload__tip">
                  支持 jpg/png/gif 格式，单个文件不超过 5MB，最多上传 5 张图片
                </div>
              </template>
            </el-upload>
          </el-form-item>

          <el-form-item label="上传文件">
            <el-upload
              v-model:file-list="fileList"
              class="upload-demo"
              :action="uploadUrl"
              :headers="uploadHeaders"
              multiple
              :limit="3"
              :on-success="handleFileSuccess"
              :on-error="handleUploadError"
              :before-upload="beforeFileUpload"
            >
              <el-button type="primary">选择文件</el-button>
              <template #tip>
                <div class="el-upload__tip">
                  支持 pdf/doc/docx/txt 格式，单个文件不超过 10MB，最多上传 3 个文件
                </div>
              </template>
            </el-upload>
          </el-form-item>
        </el-card>

        <el-card v-if="form.category === 'repair'" class="form-card">
          <template #header>
            <span>维修详情</span>
          </template>
          
          <el-form-item label="设备类型">
            <el-select v-model="form.equipment_type" placeholder="请选择设备类型" clearable>
              <el-option label="水电设施" value="plumbing" />
              <el-option label="门窗" value="doors_windows" />
              <el-option label="家电" value="appliances" />
              <el-option label="暖通空调" value="hvac" />
              <el-option label="其他" value="other" />
            </el-select>
          </el-form-item>

          <el-form-item label="故障现象">
            <el-checkbox-group v-model="form.fault_symptoms">
              <el-checkbox label="漏水">漏水</el-checkbox>
              <el-checkbox label="堵塞">堵塞</el-checkbox>
              <el-checkbox label="损坏">损坏</el-checkbox>
              <el-checkbox label="异响">异响</el-checkbox>
              <el-checkbox label="无法开启">无法开启</el-checkbox>
              <el-checkbox label="无法关闭">无法关闭</el-checkbox>
              <el-checkbox label="其他">其他</el-checkbox>
            </el-checkbox-group>
          </el-form-item>

          <el-form-item label="是否影响正常生活">
            <el-radio-group v-model="form.affects_daily_life">
              <el-radio :label="true">是</el-radio>
              <el-radio :label="false">否</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-card>

        <el-card v-if="form.category === 'complaint'" class="form-card">
          <template #header>
            <span>投诉详情</span>
          </template>
          
          <el-form-item label="投诉对象">
            <el-radio-group v-model="form.complaint_target">
              <el-radio label="neighbor">邻居</el-radio>
              <el-radio label="property">物业</el-radio>
              <el-radio label="facility">公共设施</el-radio>
              <el-radio label="service">服务质量</el-radio>
              <el-radio label="other">其他</el-radio>
            </el-radio-group>
          </el-form-item>

          <el-form-item label="投诉类型">
            <el-select v-model="form.complaint_type" placeholder="请选择投诉类型" clearable>
              <el-option label="噪音干扰" value="noise" />
              <el-option label="环境卫生" value="hygiene" />
              <el-option label="停车问题" value="parking" />
              <el-option label="宠物问题" value="pets" />
              <el-option label="装修扰民" value="renovation" />
              <el-option label="其他" value="other" />
            </el-select>
          </el-form-item>

          <el-form-item label="发生时间">
            <el-date-picker
              v-model="form.incident_time"
              type="datetime"
              placeholder="请选择事件发生时间"
              format="YYYY-MM-DD HH:mm"
              value-format="YYYY-MM-DD HH:mm:ss"
            />
          </el-form-item>
        </el-card>

        <el-card class="form-card">
          <template #header>
            <span>预览</span>
          </template>
          
          <div class="work-order-preview">
            <div class="preview-item">
              <strong>标题：</strong>{{ form.title || '未填写' }}
            </div>
            <div class="preview-item">
              <strong>分类：</strong>
              <el-tag :type="getCategoryTag(form.category)" size="small">
                {{ getCategoryName(form.category) }}
              </el-tag>
            </div>
            <div class="preview-item">
              <strong>优先级：</strong>
              <el-tag :type="getPriorityTag(form.priority)" size="small">
                {{ getPriorityName(form.priority) }}
              </el-tag>
            </div>
            <div class="preview-item">
              <strong>联系方式：</strong>{{ form.contact || '未填写' }}
            </div>
            <div class="preview-item">
              <strong>位置：</strong>
              {{ getLocationText() || '未填写' }}
            </div>
            <div class="preview-item">
              <strong>描述：</strong>{{ form.description || '未填写' }}
            </div>
            <div v-if="form.images.length > 0" class="preview-item">
              <strong>图片：</strong>{{ form.images.length }} 张
            </div>
            <div v-if="form.attachments.length > 0" class="preview-item">
              <strong>附件：</strong>{{ form.attachments.length }} 个
            </div>
          </div>
        </el-card>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElForm } from 'element-plus'
import { ArrowLeft, Plus } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { getToken } from '@/utils/auth'
import { showMessage } from '@/utils/message'

const router = useRouter()
const userStore = useUserStore()

// 表单引用
const formRef = ref<InstanceType<typeof ElForm>>()

// 加载状态
const saving = ref(false)
const submitting = ref(false)

// 文件列表
const imageList = ref([])
const fileList = ref([])

// 上传配置
const uploadUrl = ref('/api/upload/attachments')
const uploadHeaders = ref({
  Authorization: `Bearer ${getToken()}`
})

// 表单数据
const form = reactive({
  title: '',
  description: '',
  category: 'repair',
  priority: 'medium',
  contact: '',
  expected_completion_date: '',
  building: '',
  unit: '',
  room: '',
  location: '',
  equipment_type: '',
  fault_symptoms: [] as string[],
  affects_daily_life: false,
  complaint_target: '',
  complaint_type: '',
  incident_time: '',
  images: [] as string[],
  attachments: [] as string[]
})

// 表单验证规则
const rules = {
  title: [
    { required: true, message: '请输入工单标题', trigger: 'blur' },
    { min: 5, max: 100, message: '标题长度在 5 到 100 个字符', trigger: 'blur' }
  ],
  category: [
    { required: true, message: '请选择工单分类', trigger: 'change' }
  ],
  priority: [
    { required: true, message: '请选择优先级', trigger: 'change' }
  ],
  contact: [
    { required: true, message: '请输入联系方式', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入问题描述', trigger: 'blur' },
    { min: 10, message: '问题描述至少需要 10 个字符', trigger: 'blur' }
  ]
}

// 获取分类标签
const getCategoryTag = (category: string) => {
  const tagMap: Record<string, string> = {
    repair: 'danger',
    complaint: 'warning',
    suggestion: 'success',
    inquiry: 'info',
    other: ''
  }
  return tagMap[category] || ''
}

// 获取分类名称
const getCategoryName = (category: string) => {
  const nameMap: Record<string, string> = {
    repair: '维修',
    complaint: '投诉',
    suggestion: '建议',
    inquiry: '咨询',
    other: '其他'
  }
  return nameMap[category] || category
}

// 获取优先级标签
const getPriorityTag = (priority: string) => {
  const tagMap: Record<string, string> = {
    low: 'info',
    medium: '',
    high: 'warning',
    urgent: 'danger'
  }
  return tagMap[priority] || ''
}

// 获取优先级名称
const getPriorityName = (priority: string) => {
  const nameMap: Record<string, string> = {
    low: '低',
    medium: '中',
    high: '高',
    urgent: '紧急'
  }
  return nameMap[priority] || priority
}

// 获取位置文本
const getLocationText = () => {
  const parts = []
  if (form.building) parts.push(`${form.building}栋`)
  if (form.unit) parts.push(form.unit)
  if (form.room) parts.push(form.room)
  if (form.location) parts.push(form.location)
  return parts.join(' ')
}

// 返回上一页
const goBack = () => {
  router.back()
}

// 图片上传成功
const handleImageSuccess = (response: any, file: any) => {
  if (response.code === 200) {
    form.images.push(response.data.url)
    showMessage.success('图片上传成功')
  } else {
    showMessage.error(response.message || '图片上传失败')
  }
}

// 文件上传成功
const handleFileSuccess = (response: any, file: any) => {
  if (response.code === 200) {
    form.attachments.push(response.data.url)
    showMessage.success('文件上传成功')
  } else {
    showMessage.error(response.message || '文件上传失败')
  }
}

// 上传失败
const handleUploadError = (error: any) => {
  console.error('文件上传失败:', error)
  showMessage.error('文件上传失败')
}

// 图片上传前检查
const beforeImageUpload = (file: File) => {
  const allowedTypes = ['image/jpeg', 'image/png', 'image/gif']
  const isAllowedType = allowedTypes.includes(file.type)
  const isLt5M = file.size / 1024 / 1024 < 5

  if (!isAllowedType) {
    showMessage.error('只能上传 JPG/PNG/GIF 格式的图片!')
    return false
  }
  if (!isLt5M) {
    showMessage.error('图片大小不能超过 5MB!')
    return false
  }
  return true
}

// 文件上传前检查
const beforeFileUpload = (file: File) => {
  const allowedTypes = [
    'application/pdf',
    'application/msword',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    'text/plain'
  ]
  const isAllowedType = allowedTypes.includes(file.type)
  const isLt10M = file.size / 1024 / 1024 < 10

  if (!isAllowedType) {
    showMessage.error('只能上传 PDF/DOC/DOCX/TXT 格式的文件!')
    return false
  }
  if (!isLt10M) {
    showMessage.error('文件大小不能超过 10MB!')
    return false
  }
  return true
}

// 保存草稿
const saveDraft = async () => {
  if (!formRef.value) return

  try {
    saving.value = true

    // TODO: 调用API保存草稿
    const data = {
      ...form,
      status: 'draft'
    }
    
    showMessage.success('草稿保存成功')
    
  } catch (error: any) {
    console.error('保存草稿失败:', error)
    showMessage.error(error.message || '保存草稿失败')
  } finally {
    saving.value = false
  }
}

// 提交工单
const submitWorkOrder = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
    submitting.value = true

    // TODO: 调用API提交工单
    const data = {
      ...form,
      status: 'pending',
      submitter_id: userStore.userInfo?.id
    }
    
    showMessage.success('工单提交成功')
    router.push('/work-orders')
    
  } catch (error: any) {
    console.error('提交工单失败:', error)
    if (error.message) {
      showMessage.error(error.message)
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.create-work-order-page {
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

.work-order-form {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.form-card {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.upload-demo {
  width: 100%;
}

.work-order-preview {
  background: var(--el-fill-color-lighter);
  padding: 16px;
  border-radius: 8px;
}

.preview-item {
  margin-bottom: 12px;
  line-height: 1.6;
}

.preview-item:last-child {
  margin-bottom: 0;
}

/* 响应式 */
@media (max-width: 768px) {
  .create-work-order-page {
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
  
  .work-order-form .el-form-item {
    margin-bottom: 20px;
  }
}
</style>
