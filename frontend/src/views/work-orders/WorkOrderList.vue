// 工单列表页面
<template>
  <div class="work-orders-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <h1 class="page-title">工单管理</h1>
        <el-badge :value="statistics.pending" class="header-badge">
          <el-tag type="warning">待处理</el-tag>
        </el-badge>
      </div>
      <div class="header-right">
        <el-button type="primary" @click="$router.push('/work-orders/create')">
          创建工单
        </el-button>
      </div>
    </div>

    <!-- 统计卡片 -->
    <div class="statistics-cards">
      <el-row :gutter="16">
        <el-col :xs="12" :sm="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon pending">
                <el-icon><Clock /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-number">{{ statistics.pending }}</div>
                <div class="stat-label">待处理</div>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="12" :sm="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon processing">
                <el-icon><Loading /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-number">{{ statistics.processing }}</div>
                <div class="stat-label">处理中</div>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="12" :sm="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon completed">
                <el-icon><Check /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-number">{{ statistics.completed }}</div>
                <div class="stat-label">已完成</div>
              </div>
            </div>
          </el-card>
        </el-col>
        <el-col :xs="12" :sm="6">
          <el-card class="stat-card">
            <div class="stat-content">
              <div class="stat-icon total">
                <el-icon><Document /></el-icon>
              </div>
              <div class="stat-info">
                <div class="stat-number">{{ statistics.total }}</div>
                <div class="stat-label">总工单</div>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>

    <!-- 搜索和筛选 -->
    <el-card class="filter-card">
      <el-form :model="filters" inline class="filter-form">
        <el-form-item label="搜索">
          <el-input
            v-model="filters.keyword"
            placeholder="搜索工单标题、描述或编号"
            :prefix-icon="Search"
            clearable
            style="width: 250px"
            @keyup.enter="loadWorkOrders"
          />
        </el-form-item>
        
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="全部状态" clearable>
            <el-option label="待处理" value="pending" />
            <el-option label="处理中" value="processing" />
            <el-option label="已完成" value="completed" />
            <el-option label="已关闭" value="closed" />
          </el-select>
        </el-form-item>

        <el-form-item label="优先级">
          <el-select v-model="filters.priority" placeholder="全部优先级" clearable>
            <el-option label="低" value="low" />
            <el-option label="中" value="medium" />
            <el-option label="高" value="high" />
            <el-option label="紧急" value="urgent" />
          </el-select>
        </el-form-item>

        <el-form-item label="分类">
          <el-select v-model="filters.category" placeholder="全部分类" clearable>
            <el-option label="维修" value="repair" />
            <el-option label="投诉" value="complaint" />
            <el-option label="建议" value="suggestion" />
            <el-option label="咨询" value="inquiry" />
            <el-option label="其他" value="other" />
          </el-select>
        </el-form-item>

        <el-form-item label="时间范围">
          <el-date-picker
            v-model="filters.dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="loadWorkOrders" :loading="loading">
            搜索
          </el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 工单列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>工单列表</span>
          <div class="header-actions">
            <el-button 
              size="small" 
              @click="exportWorkOrders"
              :loading="exporting"
            >
              导出
            </el-button>
            <el-dropdown @command="handleBatchAction">
              <el-button size="small">
                批量操作 <el-icon><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="assign">批量分配</el-dropdown-item>
                  <el-dropdown-item command="close">批量关闭</el-dropdown-item>
                  <el-dropdown-item command="export">导出选中</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </template>

      <el-table
        v-loading="loading"
        :data="workOrders"
        @selection-change="handleSelectionChange"
        @sort-change="handleSortChange"
        class="work-orders-table"
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="id" label="工单编号" width="120" sortable="custom">
          <template #default="{ row }">
            <el-link 
              type="primary" 
              @click="$router.push(`/work-orders/${row.id}`)"
            >
              #{{ row.id }}
            </el-link>
          </template>
        </el-table-column>

        <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />

        <el-table-column prop="category" label="分类" width="100">
          <template #default="{ row }">
            <el-tag :type="getCategoryTag(row.category)" size="small">
              {{ getCategoryName(row.category) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="priority" label="优先级" width="100">
          <template #default="{ row }">
            <el-tag :type="getPriorityTag(row.priority)" size="small">
              {{ getPriorityName(row.priority) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusTag(row.status)" size="small">
              {{ getStatusName(row.status) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="submitter" label="提交人" width="120">
          <template #default="{ row }">
            <div class="user-info">
              <el-avatar :size="24" :src="row.submitter?.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
              <span>{{ row.submitter?.real_name || row.submitter?.username }}</span>
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="assignee" label="处理人" width="120">
          <template #default="{ row }">
            <div v-if="row.assignee" class="user-info">
              <el-avatar :size="24" :src="row.assignee?.avatar">
                <el-icon><User /></el-icon>
              </el-avatar>
              <span>{{ row.assignee?.real_name || row.assignee?.username }}</span>
            </div>
            <span v-else class="text-placeholder">未分配</span>
          </template>
        </el-table-column>

        <el-table-column prop="created_at" label="创建时间" width="150" sortable="custom">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>

        <el-table-column prop="updated_at" label="更新时间" width="150" sortable="custom">
          <template #default="{ row }">
            {{ formatDate(row.updated_at) }}
          </template>
        </el-table-column>

        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button 
              type="primary" 
              size="small" 
              text
              @click="$router.push(`/work-orders/${row.id}`)"
            >
              查看
            </el-button>
            <el-dropdown 
              @command="(command) => handleRowAction(command, row)"
              trigger="click"
            >
              <el-button type="primary" size="small" text>
                更多 <el-icon><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item 
                    v-if="row.status === 'pending'" 
                    command="assign"
                  >
                    分配
                  </el-dropdown-item>
                  <el-dropdown-item 
                    v-if="row.status === 'processing'" 
                    command="complete"
                  >
                    完成
                  </el-dropdown-item>
                  <el-dropdown-item 
                    v-if="row.status !== 'closed'" 
                    command="close"
                  >
                    关闭
                  </el-dropdown-item>
                  <el-dropdown-item command="edit">编辑</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="table-pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadWorkOrders"
          @current-change="loadWorkOrders"
        />
      </div>
    </el-card>

    <!-- 分配工单对话框 -->
    <el-dialog
      v-model="showAssignDialog"
      title="分配工单"
      width="500px"
    >
      <el-form :model="assignForm" label-width="80px">
        <el-form-item label="处理人">
          <el-select
            v-model="assignForm.assignee_id"
            placeholder="请选择处理人"
            filterable
            remote
            :remote-method="searchStaff"
            :loading="searchingStaff"
            style="width: 100%"
          >
            <el-option
              v-for="staff in availableStaff"
              :key="staff.id"
              :label="staff.real_name || staff.username"
              :value="staff.id"
            >
              <div class="staff-option">
                <el-avatar :size="24" :src="staff.avatar">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span>{{ staff.real_name || staff.username }}</span>
                <el-tag v-if="staff.department" size="small" type="info">
                  {{ staff.department }}
                </el-tag>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="assignForm.remark"
            type="textarea"
            :rows="3"
            placeholder="分配说明（可选）"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAssignDialog = false">取消</el-button>
        <el-button 
          type="primary" 
          @click="confirmAssign"
          :loading="assigning"
        >
          确定分配
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { 
  Search, 
  ArrowDown, 
  Clock, 
  Loading, 
  Check, 
  Document,
  User
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'
import type { WorkOrder } from '@/types/work-order'

const router = useRouter()
const userStore = useUserStore()

// 加载状态
const loading = ref(false)
const exporting = ref(false)
const assigning = ref(false)
const searchingStaff = ref(false)

// 统计数据
const statistics = ref({
  pending: 15,
  processing: 8,
  completed: 42,
  total: 65
})

// 筛选条件
const filters = reactive({
  keyword: '',
  status: '',
  priority: '',
  category: '',
  dateRange: [] as string[]
})

// 分页信息
const pagination = reactive({
  page: 1,
  size: 20,
  total: 0
})

// 工单列表
const workOrders = ref<WorkOrder[]>([])

// 选中的工单
const selectedWorkOrders = ref<WorkOrder[]>([])

// 分配对话框
const showAssignDialog = ref(false)
const assignForm = reactive({
  assignee_id: undefined as number | undefined,
  remark: '',
  work_order_ids: [] as number[]
})

// 可用staff列表
const availableStaff = ref([
  { id: 3, username: 'repair1', real_name: '维修师傅', department: '维修部', avatar: '' },
  { id: 4, username: 'cleaner1', real_name: '保洁员', department: '保洁部', avatar: '' },
  { id: 5, username: 'security1', real_name: '保安', department: '安保部', avatar: '' }
])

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

// 加载工单列表
const loadWorkOrders = async () => {
  try {
    loading.value = true
    
    // TODO: 调用API获取工单列表
    // 模拟数据
    const mockData = [
      {
        id: 1,
        title: '卫生间水龙头漏水',
        description: '主卧卫生间洗手盆水龙头一直滴水，需要维修',
        category: 'repair',
        priority: 'high',
        status: 'pending',
        submitter: { id: 2, username: 'zhangsan', real_name: '张三', avatar: '' },
        assignee: null,
        created_at: '2024-01-15T08:30:00Z',
        updated_at: '2024-01-15T08:30:00Z'
      },
      {
        id: 2,
        title: '邻居噪音投诉',
        description: '楼上邻居夜间经常发出噪音，影响休息',
        category: 'complaint',
        priority: 'medium',
        status: 'processing',
        submitter: { id: 4, username: 'lisi', real_name: '李四', avatar: '' },
        assignee: { id: 5, username: 'manager1', real_name: '物业经理', avatar: '' },
        created_at: '2024-01-14T20:15:00Z',
        updated_at: '2024-01-15T09:20:00Z'
      },
      {
        id: 3,
        title: '建议增加健身设施',
        description: '小区缺少健身设施，建议在公共区域增加一些健身器材',
        category: 'suggestion',
        priority: 'low',
        status: 'completed',
        submitter: { id: 6, username: 'wangwu', real_name: '王五', avatar: '' },
        assignee: { id: 7, username: 'admin', real_name: '管理员', avatar: '' },
        created_at: '2024-01-10T14:00:00Z',
        updated_at: '2024-01-12T16:30:00Z'
      }
    ]
    
    workOrders.value = mockData
    pagination.total = mockData.length
    
  } catch (error: any) {
    console.error('加载工单列表失败:', error)
    showMessage.error(error.message || '加载工单列表失败')
  } finally {
    loading.value = false
  }
}

// 重置筛选条件
const resetFilters = () => {
  Object.keys(filters).forEach(key => {
    if (key === 'dateRange') {
      filters[key] = []
    } else {
      filters[key] = ''
    }
  })
  loadWorkOrders()
}

// 处理选择变化
const handleSelectionChange = (selection: WorkOrder[]) => {
  selectedWorkOrders.value = selection
}

// 处理排序变化
const handleSortChange = ({ prop, order }: any) => {
  // TODO: 实现排序
  console.log('排序:', prop, order)
  loadWorkOrders()
}

// 导出工单
const exportWorkOrders = async () => {
  try {
    exporting.value = true
    // TODO: 调用API导出工单
    showMessage.success('导出成功')
  } catch (error: any) {
    console.error('导出失败:', error)
    showMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

// 批量操作
const handleBatchAction = (command: string) => {
  if (selectedWorkOrders.value.length === 0) {
    showMessage.warning('请先选择要操作的工单')
    return
  }
  
  switch (command) {
    case 'assign':
      showAssignDialog.value = true
      assignForm.work_order_ids = selectedWorkOrders.value.map(item => item.id)
      break
    case 'close':
      batchClose()
      break
    case 'export':
      exportSelected()
      break
  }
}

// 行操作
const handleRowAction = (command: string, row: WorkOrder) => {
  switch (command) {
    case 'assign':
      showAssignDialog.value = true
      assignForm.work_order_ids = [row.id]
      break
    case 'complete':
      completeWorkOrder(row)
      break
    case 'close':
      closeWorkOrder(row)
      break
    case 'edit':
      router.push(`/work-orders/edit/${row.id}`)
      break
  }
}

// 搜索员工
const searchStaff = async (query: string) => {
  if (!query) return
  
  try {
    searchingStaff.value = true
    // TODO: 调用API搜索员工
    // 这里使用模拟数据过滤
    const filtered = availableStaff.value.filter(staff =>
      staff.real_name?.toLowerCase().includes(query.toLowerCase()) ||
      staff.username.toLowerCase().includes(query.toLowerCase()) ||
      staff.department?.toLowerCase().includes(query.toLowerCase())
    )
    availableStaff.value = filtered
  } catch (error: any) {
    console.error('搜索员工失败:', error)
    showMessage.error('搜索员工失败')
  } finally {
    searchingStaff.value = false
  }
}

// 确认分配
const confirmAssign = async () => {
  if (!assignForm.assignee_id) {
    showMessage.error('请选择处理人')
    return
  }
  
  try {
    assigning.value = true
    
    // TODO: 调用API分配工单
    showMessage.success('工单分配成功')
    showAssignDialog.value = false
    
    // 重置表单
    assignForm.assignee_id = undefined
    assignForm.remark = ''
    assignForm.work_order_ids = []
    
    // 重新加载列表
    loadWorkOrders()
    
  } catch (error: any) {
    console.error('分配工单失败:', error)
    showMessage.error(error.message || '分配工单失败')
  } finally {
    assigning.value = false
  }
}

// 批量关闭
const batchClose = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要关闭选中的 ${selectedWorkOrders.value.length} 个工单吗？`,
      '批量关闭工单',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // TODO: 调用API批量关闭工单
    showMessage.success('批量关闭成功')
    loadWorkOrders()
    
  } catch (error) {
    // 用户取消
  }
}

// 导出选中
const exportSelected = async () => {
  try {
    // TODO: 调用API导出选中的工单
    showMessage.success('导出成功')
  } catch (error: any) {
    console.error('导出失败:', error)
    showMessage.error('导出失败')
  }
}

// 完成工单
const completeWorkOrder = async (workOrder: WorkOrder) => {
  try {
    // TODO: 调用API完成工单
    showMessage.success('工单已完成')
    loadWorkOrders()
  } catch (error: any) {
    console.error('完成工单失败:', error)
    showMessage.error('操作失败')
  }
}

// 关闭工单
const closeWorkOrder = async (workOrder: WorkOrder) => {
  try {
    await ElMessageBox.confirm('确定要关闭这个工单吗？', '关闭工单', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // TODO: 调用API关闭工单
    showMessage.success('工单已关闭')
    loadWorkOrders()
    
  } catch (error) {
    // 用户取消
  }
}

onMounted(() => {
  loadWorkOrders()
})
</script>

<style scoped>
.work-orders-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.header-badge {
  margin: 0;
}

.statistics-cards {
  margin-bottom: 24px;
}

.stat-card {
  height: 100px;
  cursor: pointer;
  transition: all 0.3s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 16px;
  height: 100%;
}

.stat-icon {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  color: #fff;
}

.stat-icon.pending {
  background: linear-gradient(135deg, #f39c12, #e67e22);
}

.stat-icon.processing {
  background: linear-gradient(135deg, #3498db, #2980b9);
}

.stat-icon.completed {
  background: linear-gradient(135deg, #27ae60, #229954);
}

.stat-icon.total {
  background: linear-gradient(135deg, #8e44ad, #7d3c98);
}

.stat-info {
  flex: 1;
}

.stat-number {
  font-size: 28px;
  font-weight: 700;
  color: var(--el-text-color-primary);
  line-height: 1;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.filter-card {
  margin-bottom: 24px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.table-card {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.work-orders-table {
  width: 100%;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.text-placeholder {
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.table-pagination {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

.staff-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 响应式 */
@media (max-width: 768px) {
  .work-orders-page {
    padding: 16px;
  }
  
  .page-header {
    flex-direction: column;
    gap: 16px;
    align-items: stretch;
  }
  
  .filter-form {
    flex-direction: column;
  }
  
  .filter-form .el-form-item {
    margin-bottom: 16px;
  }
  
  .card-header {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }
  
  .header-actions {
    justify-content: flex-end;
  }
  
  .work-orders-table .el-table__body-wrapper {
    overflow-x: auto;
  }
}
</style>
