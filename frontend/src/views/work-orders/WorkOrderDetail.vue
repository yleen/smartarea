// 工单详情页面
<template>
  <div class="work-order-detail-page">
    <div class="page-container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-left">
          <el-button :icon="ArrowLeft" @click="goBack">返回</el-button>
          <h1 class="page-title">工单详情</h1>
          <el-tag v-if="workOrder" :type="getStatusTag(workOrder.status)">
            {{ getStatusName(workOrder.status) }}
          </el-tag>
        </div>
        <div v-if="workOrder" class="header-right">
          <el-dropdown @command="handleAction" trigger="click">
            <el-button type="primary">
              操作 <el-icon><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item 
                  v-if="workOrder.status === 'pending' && canAssign" 
                  command="assign"
                >
                  分配处理人
                </el-dropdown-item>
                <el-dropdown-item 
                  v-if="workOrder.status === 'pending' && canProcess" 
                  command="start"
                >
                  开始处理
                </el-dropdown-item>
                <el-dropdown-item 
                  v-if="workOrder.status === 'processing' && canProcess" 
                  command="complete"
                >
                  完成工单
                </el-dropdown-item>
                <el-dropdown-item 
                  v-if="workOrder.status !== 'closed'" 
                  command="close"
                >
                  关闭工单
                </el-dropdown-item>
                <el-dropdown-item 
                  v-if="canEdit" 
                  command="edit"
                >
                  编辑工单
                </el-dropdown-item>
                <el-dropdown-item command="print" divided>
                  打印工单
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>

      <!-- 加载状态 -->
      <div v-if="loading" class="loading-container">
        <el-skeleton :rows="15" animated />
      </div>

      <!-- 工单内容 -->
      <div v-else-if="workOrder" class="work-order-content">
        <!-- 基本信息 -->
        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>基本信息</span>
              <div class="header-tags">
                <el-tag :type="getCategoryTag(workOrder.category)" size="small">
                  {{ getCategoryName(workOrder.category) }}
                </el-tag>
                <el-tag :type="getPriorityTag(workOrder.priority)" size="small">
                  {{ getPriorityName(workOrder.priority) }}
                </el-tag>
              </div>
            </div>
          </template>
          
          <el-descriptions :column="2" border>
            <el-descriptions-item label="工单编号">
              #{{ workOrder.id }}
            </el-descriptions-item>
            <el-descriptions-item label="工单标题">
              {{ workOrder.title }}
            </el-descriptions-item>
            <el-descriptions-item label="提交人">
              <div class="user-info">
                <el-avatar :size="24" :src="workOrder.submitter?.avatar">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span>{{ workOrder.submitter?.real_name || workOrder.submitter?.username }}</span>
              </div>
            </el-descriptions-item>
            <el-descriptions-item label="处理人">
              <div v-if="workOrder.assignee" class="user-info">
                <el-avatar :size="24" :src="workOrder.assignee?.avatar">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span>{{ workOrder.assignee?.real_name || workOrder.assignee?.username }}</span>
              </div>
              <span v-else class="text-placeholder">未分配</span>
            </el-descriptions-item>
            <el-descriptions-item label="联系方式">
              {{ workOrder.contact }}
            </el-descriptions-item>
            <el-descriptions-item label="创建时间">
              {{ formatDate(workOrder.created_at) }}
            </el-descriptions-item>
            <el-descriptions-item label="更新时间">
              {{ formatDate(workOrder.updated_at) }}
            </el-descriptions-item>
            <el-descriptions-item label="期望完成时间">
              {{ workOrder.expected_completion_date ? formatDate(workOrder.expected_completion_date) : '无' }}
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- 位置信息 -->
        <el-card v-if="getLocationText()" class="info-card">
          <template #header>
            <span>位置信息</span>
          </template>
          
          <div class="location-info">
            <el-icon><Location /></el-icon>
            <span>{{ getLocationText() }}</span>
          </div>
        </el-card>

        <!-- 问题描述 -->
        <el-card class="info-card">
          <template #header>
            <span>问题描述</span>
          </template>
          
          <div class="description-content">
            {{ workOrder.description }}
          </div>
        </el-card>

        <!-- 维修详情 -->
        <el-card v-if="workOrder.category === 'repair' && hasRepairDetails()" class="info-card">
          <template #header>
            <span>维修详情</span>
          </template>
          
          <el-descriptions :column="2" border>
            <el-descriptions-item v-if="workOrder.equipment_type" label="设备类型">
              {{ getEquipmentTypeName(workOrder.equipment_type) }}
            </el-descriptions-item>
            <el-descriptions-item v-if="workOrder.fault_symptoms?.length" label="故障现象">
              <div class="fault-symptoms">
                <el-tag
                  v-for="symptom in workOrder.fault_symptoms"
                  :key="symptom"
                  size="small"
                  class="symptom-tag"
                >
                  {{ symptom }}
                </el-tag>
              </div>
            </el-descriptions-item>
            <el-descriptions-item v-if="workOrder.affects_daily_life !== undefined" label="影响日常生活">
              <el-tag :type="workOrder.affects_daily_life ? 'danger' : 'success'" size="small">
                {{ workOrder.affects_daily_life ? '是' : '否' }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- 投诉详情 -->
        <el-card v-if="workOrder.category === 'complaint' && hasComplaintDetails()" class="info-card">
          <template #header>
            <span>投诉详情</span>
          </template>
          
          <el-descriptions :column="2" border>
            <el-descriptions-item v-if="workOrder.complaint_target" label="投诉对象">
              {{ getComplaintTargetName(workOrder.complaint_target) }}
            </el-descriptions-item>
            <el-descriptions-item v-if="workOrder.complaint_type" label="投诉类型">
              {{ getComplaintTypeName(workOrder.complaint_type) }}
            </el-descriptions-item>
            <el-descriptions-item v-if="workOrder.incident_time" label="事件发生时间">
              {{ formatDate(workOrder.incident_time) }}
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- 附件 -->
        <el-card v-if="workOrder.images?.length || workOrder.attachments?.length" class="info-card">
          <template #header>
            <span>附件</span>
          </template>
          
          <!-- 图片 -->
          <div v-if="workOrder.images?.length" class="attachment-section">
            <h4>图片</h4>
            <div class="image-gallery">
              <el-image
                v-for="(image, index) in workOrder.images"
                :key="index"
                :src="image"
                :preview-src-list="workOrder.images"
                :initial-index="index"
                fit="cover"
                class="gallery-image"
              />
            </div>
          </div>

          <!-- 文件 -->
          <div v-if="workOrder.attachments?.length" class="attachment-section">
            <h4>文件</h4>
            <div class="file-list">
              <div
                v-for="(file, index) in workOrder.attachments"
                :key="index"
                class="file-item"
              >
                <el-icon><Document /></el-icon>
                <span class="file-name">{{ getFileName(file) }}</span>
                <el-button 
                  type="primary" 
                  size="small" 
                  text
                  @click="downloadFile(file)"
                >
                  下载
                </el-button>
              </div>
            </div>
          </div>
        </el-card>

        <!-- 处理记录 -->
        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>处理记录</span>
              <el-button 
                v-if="canAddRecord" 
                type="primary" 
                size="small"
                @click="showAddRecord = true"
              >
                添加记录
              </el-button>
            </div>
          </template>
          
          <el-timeline v-if="workOrder.records?.length">
            <el-timeline-item
              v-for="(record, index) in workOrder.records"
              :key="index"
              :timestamp="formatDate(record.created_at)"
              placement="top"
              :type="getRecordType(record.type)"
            >
              <div class="record-content">
                <div class="record-header">
                  <strong>{{ getRecordTypeName(record.type) }}</strong>
                  <span class="record-author">{{ record.author?.real_name }}</span>
                </div>
                <div class="record-description">{{ record.description }}</div>
                <div v-if="record.attachments?.length" class="record-attachments">
                  <el-tag
                    v-for="attachment in record.attachments"
                    :key="attachment"
                    size="small"
                    class="attachment-tag"
                  >
                    {{ getFileName(attachment) }}
                  </el-tag>
                </div>
              </div>
            </el-timeline-item>
          </el-timeline>
          
          <el-empty v-else description="暂无处理记录" />
        </el-card>
      </div>

      <!-- 错误状态 -->
      <div v-else class="error-container">
        <el-result 
          icon="error" 
          title="工单不存在" 
          sub-title="您要查看的工单可能已被删除或不存在"
        >
          <template #extra>
            <el-button type="primary" @click="goBack">返回列表</el-button>
          </template>
        </el-result>
      </div>
    </div>

    <!-- 添加处理记录对话框 -->
    <el-dialog
      v-model="showAddRecord"
      title="添加处理记录"
      width="600px"
    >
      <el-form :model="recordForm" label-width="100px">
        <el-form-item label="记录类型">
          <el-select v-model="recordForm.type" placeholder="请选择记录类型">
            <el-option label="开始处理" value="start" />
            <el-option label="处理中" value="processing" />
            <el-option label="暂停处理" value="pause" />
            <el-option label="完成处理" value="complete" />
            <el-option label="备注说明" value="remark" />
          </el-select>
        </el-form-item>
        <el-form-item label="记录描述">
          <el-input
            v-model="recordForm.description"
            type="textarea"
            :rows="4"
            placeholder="请输入处理记录描述"
          />
        </el-form-item>
        <el-form-item label="上传附件">
          <el-upload
            v-model:file-list="recordFileList"
            :action="uploadUrl"
            :headers="uploadHeaders"
            multiple
            :limit="3"
            :on-success="handleRecordFileSuccess"
            :on-error="handleUploadError"
          >
            <el-button type="primary">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">
                最多上传 3 个文件，单个文件不超过 10MB
              </div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddRecord = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="addRecord"
          :loading="addingRecord"
        >
          添加
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { 
  ArrowLeft, 
  ArrowDown, 
  User, 
  Location, 
  Document 
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { getToken } from '@/utils/auth'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'
import type { WorkOrder } from '@/types/work-order'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// 加载状态
const loading = ref(true)
const addingRecord = ref(false)

// 工单数据
const workOrder = ref<WorkOrder | null>(null)

// 添加记录
const showAddRecord = ref(false)
const recordForm = reactive({
  type: '',
  description: '',
  attachments: [] as string[]
})
const recordFileList = ref([])

// 上传配置
const uploadUrl = ref('/api/upload/attachments')
const uploadHeaders = ref({
  Authorization: `Bearer ${getToken()}`
})

// 权限检查
const canAssign = computed(() => {
  const userRole = userStore.userInfo?.role
  return ['admin', 'manager'].includes(userRole || '')
})

const canProcess = computed(() => {
  const userRole = userStore.userInfo?.role
  const userId = userStore.userInfo?.id
  return ['admin', 'manager', 'staff'].includes(userRole || '') || 
         workOrder.value?.assignee?.id === userId
})

const canEdit = computed(() => {
  const userRole = userStore.userInfo?.role
  const userId = userStore.userInfo?.id
  return ['admin', 'manager'].includes(userRole || '') || 
         workOrder.value?.submitter?.id === userId
})

const canAddRecord = computed(() => {
  return canProcess.value && workOrder.value?.status !== 'closed'
})

// 获取状态标签
const getStatusTag = (status: string) => {
  const tagMap: Record<string, string> = {
    pending: 'warning',
    processing: 'primary',
    completed: 'success',
    closed: 'info'
  }
  return tagMap[status] || ''
}

// 获取状态名称
const getStatusName = (status: string) => {
  const nameMap: Record<string, string> = {
    pending: '待处理',
    processing: '处理中',
    completed: '已完成',
    closed: '已关闭'
  }
  return nameMap[status] || status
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
  if (!workOrder.value) return ''
  
  const parts = []
  if (workOrder.value.building) parts.push(`${workOrder.value.building}栋`)
  if (workOrder.value.unit) parts.push(workOrder.value.unit)
  if (workOrder.value.room) parts.push(workOrder.value.room)
  if (workOrder.value.location) parts.push(workOrder.value.location)
  return parts.join(' ')
}

// 获取文件名
const getFileName = (url: string) => {
  return url.split('/').pop() || '未知文件'
}

// 检查是否有维修详情
const hasRepairDetails = () => {
  if (!workOrder.value) return false
  return workOrder.value.equipment_type || 
         workOrder.value.fault_symptoms?.length || 
         workOrder.value.affects_daily_life !== undefined
}

// 检查是否有投诉详情
const hasComplaintDetails = () => {
  if (!workOrder.value) return false
  return workOrder.value.complaint_target || 
         workOrder.value.complaint_type || 
         workOrder.value.incident_time
}

// 获取设备类型名称
const getEquipmentTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    plumbing: '水电设施',
    doors_windows: '门窗',
    appliances: '家电',
    hvac: '暖通空调',
    other: '其他'
  }
  return nameMap[type] || type
}

// 获取投诉对象名称
const getComplaintTargetName = (target: string) => {
  const nameMap: Record<string, string> = {
    neighbor: '邻居',
    property: '物业',
    facility: '公共设施',
    service: '服务质量',
    other: '其他'
  }
  return nameMap[target] || target
}

// 获取投诉类型名称
const getComplaintTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    noise: '噪音干扰',
    hygiene: '环境卫生',
    parking: '停车问题',
    pets: '宠物问题',
    renovation: '装修扰民',
    other: '其他'
  }
  return nameMap[type] || type
}

// 获取记录类型
const getRecordType = (type: string) => {
  const typeMap: Record<string, string> = {
    start: 'primary',
    processing: 'warning',
    pause: 'info',
    complete: 'success',
    remark: ''
  }
  return typeMap[type] || ''
}

// 获取记录类型名称
const getRecordTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    start: '开始处理',
    processing: '处理中',
    pause: '暂停处理',
    complete: '完成处理',
    remark: '备注说明'
  }
  return nameMap[type] || type
}

// 返回上一页
const goBack = () => {
  router.back()
}

// 处理操作
const handleAction = (command: string) => {
  switch (command) {
    case 'assign':
      // TODO: 显示分配对话框
      showMessage.info('分配功能开发中...')
      break
    case 'start':
      startProcessing()
      break
    case 'complete':
      completeWorkOrder()
      break
    case 'close':
      closeWorkOrder()
      break
    case 'edit':
      router.push(`/work-orders/edit/${workOrder.value?.id}`)
      break
    case 'print':
      printWorkOrder()
      break
  }
}

// 开始处理
const startProcessing = async () => {
  try {
    // TODO: 调用API开始处理
    showMessage.success('工单已开始处理')
    loadWorkOrder()
  } catch (error: any) {
    console.error('开始处理失败:', error)
    showMessage.error('操作失败')
  }
}

// 完成工单
const completeWorkOrder = async () => {
  try {
    await ElMessageBox.confirm('确定要完成这个工单吗？', '完成工单', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'success'
    })
    
    // TODO: 调用API完成工单
    showMessage.success('工单已完成')
    loadWorkOrder()
    
  } catch (error) {
    // 用户取消
  }
}

// 关闭工单
const closeWorkOrder = async () => {
  try {
    await ElMessageBox.confirm('确定要关闭这个工单吗？', '关闭工单', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // TODO: 调用API关闭工单
    showMessage.success('工单已关闭')
    loadWorkOrder()
    
  } catch (error) {
    // 用户取消
  }
}

// 打印工单
const printWorkOrder = () => {
  window.print()
}

// 下载文件
const downloadFile = (url: string) => {
  const link = document.createElement('a')
  link.href = url
  link.download = getFileName(url)
  link.click()
}

// 处理记录文件上传成功
const handleRecordFileSuccess = (response: any, file: any) => {
  if (response.code === 200) {
    recordForm.attachments.push(response.data.url)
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

// 添加处理记录
const addRecord = async () => {
  if (!recordForm.type || !recordForm.description) {
    showMessage.error('请填写记录类型和描述')
    return
  }
  
  try {
    addingRecord.value = true
    
    // TODO: 调用API添加处理记录
    const newRecord = {
      type: recordForm.type,
      description: recordForm.description,
      attachments: recordForm.attachments,
      author: userStore.userInfo,
      created_at: new Date().toISOString()
    }
    
    if (!workOrder.value?.records) {
      workOrder.value!.records = []
    }
    workOrder.value?.records.push(newRecord)
    
    showMessage.success('处理记录添加成功')
    showAddRecord.value = false
    
    // 重置表单
    recordForm.type = ''
    recordForm.description = ''
    recordForm.attachments = []
    recordFileList.value = []
    
  } catch (error: any) {
    console.error('添加处理记录失败:', error)
    showMessage.error('添加失败')
  } finally {
    addingRecord.value = false
  }
}

// 加载工单详情
const loadWorkOrder = async () => {
  try {
    loading.value = true
    const id = parseInt(route.params.id as string)
    
    // TODO: 调用API获取工单详情
    // 模拟数据
    workOrder.value = {
      id: 1,
      title: '卫生间水龙头漏水',
      description: '主卧卫生间洗手盆水龙头一直滴水，需要维修。水龙头可能是密封圈老化导致的漏水，希望能尽快处理。',
      category: 'repair',
      priority: 'high',
      status: 'processing',
      contact: '13800138000',
      expected_completion_date: '2024-01-20 18:00:00',
      building: 'A',
      unit: '1单元',
      room: '101',
      location: '主卧卫生间',
      equipment_type: 'plumbing',
      fault_symptoms: ['漏水', '异响'],
      affects_daily_life: true,
      submitter: { 
        id: 2, 
        username: 'zhangsan', 
        real_name: '张三', 
        avatar: '' 
      },
      assignee: { 
        id: 3, 
        username: 'repair1', 
        real_name: '维修师傅', 
        avatar: '' 
      },
      images: [
        '/uploads/images/leak1.jpg',
        '/uploads/images/leak2.jpg'
      ],
      attachments: [
        '/uploads/files/repair-report.pdf'
      ],
      records: [
        {
          type: 'start',
          description: '已接收工单，准备安排维修师傅上门查看',
          author: { id: 1, real_name: '物业管理员' },
          created_at: '2024-01-15T09:00:00Z',
          attachments: []
        },
        {
          type: 'processing',
          description: '维修师傅已上门检查，确认是水龙头密封圈老化，需要更换配件',
          author: { id: 3, real_name: '维修师傅' },
          created_at: '2024-01-15T14:30:00Z',
          attachments: []
        }
      ],
      created_at: '2024-01-15T08:30:00Z',
      updated_at: '2024-01-15T14:30:00Z'
    } as WorkOrder
    
  } catch (error: any) {
    console.error('加载工单详情失败:', error)
    showMessage.error(error.message || '加载工单详情失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadWorkOrder()
})
</script>

<style scoped>
.work-order-detail-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.page-container {
  max-width: 1200px;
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

.loading-container,
.error-container {
  background: #fff;
  border-radius: 8px;
  padding: 40px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.work-order-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.info-card {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-tags {
  display: flex;
  gap: 8px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.text-placeholder {
  color: var(--el-text-color-placeholder);
  font-size: 14px;
}

.location-info {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  color: var(--el-text-color-primary);
}

.description-content {
  line-height: 1.8;
  color: var(--el-text-color-primary);
  white-space: pre-wrap;
}

.fault-symptoms {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.symptom-tag {
  margin: 0;
}

.attachment-section {
  margin-bottom: 24px;
}

.attachment-section:last-child {
  margin-bottom: 0;
}

.attachment-section h4 {
  margin: 0 0 16px 0;
  color: var(--el-text-color-primary);
}

.image-gallery {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 16px;
}

.gallery-image {
  width: 150px;
  height: 150px;
  border-radius: 8px;
  cursor: pointer;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
}

.file-name {
  flex: 1;
  color: var(--el-text-color-primary);
}

.record-content {
  padding: 12px 0;
}

.record-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.record-author {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.record-description {
  color: var(--el-text-color-regular);
  line-height: 1.6;
  margin-bottom: 8px;
}

.record-attachments {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.attachment-tag {
  margin: 0;
}

/* 打印样式 */
@media print {
  .page-header {
    box-shadow: none;
    border-bottom: 1px solid #ddd;
  }
  
  .header-right {
    display: none;
  }
  
  .info-card {
    box-shadow: none;
    border: 1px solid #ddd;
    margin-bottom: 16px;
  }
}

/* 响应式 */
@media (max-width: 768px) {
  .work-order-detail-page {
    padding: 16px;
  }
  
  .page-header {
    flex-direction: column;
    gap: 16px;
    align-items: stretch;
  }
  
  .header-left {
    justify-content: flex-start;
  }
  
  .header-right {
    align-self: flex-end;
  }
  
  .image-gallery {
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
    gap: 12px;
  }
  
  .gallery-image {
    width: 120px;
    height: 120px;
  }
  
  .file-item {
    flex-wrap: wrap;
    gap: 8px;
  }
  
  .record-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
}
</style>
