// 公告列表页面
<template>
  <div class="announcement-list-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <h1 class="page-title">公告管理</h1>
        <p class="page-subtitle">查看和管理系统公告信息</p>
      </div>
      <div class="header-right">
        <el-button 
          v-if="hasPermission(['admin', 'staff'])" 
          type="primary" 
          :icon="Plus" 
          @click="createAnnouncement"
        >
          发布公告
        </el-button>
      </div>
    </div>

    <!-- 搜索和筛选 -->
    <div class="search-section">
      <el-row :gutter="16">
        <el-col :span="8">
          <el-input
            v-model="searchForm.keyword"
            placeholder="搜索公告标题或内容"
            :prefix-icon="Search"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-col>
        <el-col :span="4">
          <el-select
            v-model="searchForm.type"
            placeholder="公告类型"
            clearable
          >
            <el-option label="通知公告" value="notice" />
            <el-option label="紧急通知" value="urgent" />
            <el-option label="活动公告" value="activity" />
            <el-option label="维护通知" value="maintenance" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-select
            v-model="searchForm.status"
            placeholder="发布状态"
            clearable
          >
            <el-option label="已发布" value="published" />
            <el-option label="草稿" value="draft" />
            <el-option label="已归档" value="archived" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" :icon="Search" @click="handleSearch">
            搜索
          </el-button>
          <el-button :icon="Refresh" @click="resetSearch">重置</el-button>
        </el-col>
      </el-row>
    </div>

    <!-- 公告统计卡片 -->
    <div class="stats-section" v-if="hasPermission(['admin', 'staff'])">
      <el-row :gutter="16">
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-icon published">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ stats.published_count }}</div>
              <div class="stat-label">已发布</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-icon draft">
              <el-icon><EditPen /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ stats.draft_count }}</div>
              <div class="stat-label">草稿</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-icon views">
              <el-icon><View /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ stats.total_views }}</div>
              <div class="stat-label">总浏览量</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card">
            <div class="stat-icon pinned">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stat-content">
              <div class="stat-value">{{ pinnedCount }}</div>
              <div class="stat-label">置顶公告</div>
            </div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 公告列表 -->
    <div class="list-section">
      <el-table
        v-loading="loading"
        :data="announcements"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column 
          v-if="hasPermission(['admin', 'staff'])" 
          type="selection" 
          width="55" 
        />
        
        <el-table-column label="标题" min-width="200">
          <template #default="{ row }">
            <div class="announcement-title">
              <el-icon v-if="row.is_pinned" color="#f56c6c" class="pin-icon">
                <Star />
              </el-icon>
              <span 
                class="title-text" 
                :class="{ pinned: row.is_pinned }"
                @click="viewAnnouncement(row.id)"
              >
                {{ row.title }}
              </span>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="getTypeTag(row.type)">
              {{ getTypeName(row.type) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusTag(row.status)">
              {{ getStatusName(row.status) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="优先级" width="100">
          <template #default="{ row }">
            <el-rate 
              v-model="row.priority" 
              :max="5" 
              disabled 
              size="small"
            />
          </template>
        </el-table-column>

        <el-table-column label="浏览量" width="100" prop="view_count" />

        <el-table-column label="发布人" width="120">
          <template #default="{ row }">
            {{ row.publisher?.real_name || row.publisher?.username }}
          </template>
        </el-table-column>

        <el-table-column label="发布时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.published_at || row.created_at) }}
          </template>
        </el-table-column>

        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" text size="small" @click="viewAnnouncement(row.id)">
              查看
            </el-button>
            
            <el-button 
              v-if="canEdit(row)" 
              type="warning" 
              text 
              size="small" 
              @click="editAnnouncement(row.id)"
            >
              编辑
            </el-button>
            
            <el-button 
              v-if="canPin(row)" 
              :type="row.is_pinned ? 'danger' : 'success'" 
              text 
              size="small" 
              @click="togglePin(row)"
            >
              {{ row.is_pinned ? '取消置顶' : '置顶' }}
            </el-button>
            
            <el-popconfirm
              v-if="canDelete(row)"
              title="确定要删除这个公告吗？"
              @confirm="deleteAnnouncement(row.id)"
            >
              <template #reference>
                <el-button type="danger" text size="small">
                  删除
                </el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-section">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>

    <!-- 批量操作 -->
    <div class="batch-actions" v-if="selectedRows.length > 0 && hasPermission(['admin', 'staff'])">
      <div class="batch-info">
        已选择 {{ selectedRows.length }} 项
      </div>
      <div class="batch-buttons">
        <el-button type="success" :icon="Star" @click="batchPin">批量置顶</el-button>
        <el-button type="warning" :icon="StarFilled" @click="batchUnpin">取消置顶</el-button>
        <el-button type="info" :icon="Document" @click="batchArchive">批量归档</el-button>
        <el-popconfirm
          title="确定要删除选中的公告吗？"
          @confirm="batchDelete"
        >
          <template #reference>
            <el-button type="danger" :icon="Delete">批量删除</el-button>
          </template>
        </el-popconfirm>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { 
  Plus, 
  Search, 
  Refresh, 
  Document, 
  EditPen, 
  View, 
  Star, 
  StarFilled,
  Delete
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'
import type { Announcement, AnnouncementStats } from '@/types/announcement'

const router = useRouter()
const userStore = useUserStore()

// 数据状态
const loading = ref(false)
const announcements = ref<Announcement[]>([])
const selectedRows = ref<Announcement[]>([])

// 搜索表单
const searchForm = reactive({
  keyword: '',
  type: '',
  status: '',
  is_pinned: undefined as boolean | undefined
})

// 分页信息
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 统计数据
const stats = ref<AnnouncementStats>({
  total_count: 0,
  published_count: 0,
  draft_count: 0,
  archived_count: 0,
  total_views: 0,
  avg_views: 0
})

// 计算属性
const pinnedCount = computed(() => 
  announcements.value.filter(item => item.is_pinned).length
)

// 权限检查
const hasPermission = (roles: string[]) => {
  const userRole = userStore.userInfo?.role
  return userRole && roles.includes(userRole)
}

// 检查是否可以编辑
const canEdit = (announcement: Announcement) => {
  if (!hasPermission(['admin', 'staff'])) return false
  return announcement.status === 'draft' || hasPermission(['admin'])
}

// 检查是否可以置顶
const canPin = (announcement: Announcement) => {
  return hasPermission(['admin', 'staff']) && announcement.status === 'published'
}

// 检查是否可以删除
const canDelete = (announcement: Announcement) => {
  if (!hasPermission(['admin', 'staff'])) return false
  return announcement.status === 'draft' || hasPermission(['admin'])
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

// 查看公告详情
const viewAnnouncement = (id: number) => {
  router.push(`/announcements/${id}`)
}

// 编辑公告
const editAnnouncement = (id: number) => {
  router.push(`/announcements/edit/${id}`)
}

// 创建公告
const createAnnouncement = () => {
  router.push('/announcements/create')
}

// 切换置顶状态
const togglePin = async (announcement: Announcement) => {
  try {
    // TODO: 调用API切换置顶状态
    announcement.is_pinned = !announcement.is_pinned
    showMessage.success(`已${announcement.is_pinned ? '置顶' : '取消置顶'}公告`)
  } catch (error: any) {
    showMessage.error(error.message || '操作失败')
  }
}

// 删除公告
const deleteAnnouncement = async (id: number) => {
  try {
    // TODO: 调用API删除公告
    await loadAnnouncements()
    showMessage.success('删除成功')
  } catch (error: any) {
    showMessage.error(error.message || '删除失败')
  }
}

// 搜索
const handleSearch = () => {
  pagination.page = 1
  loadAnnouncements()
}

// 重置搜索
const resetSearch = () => {
  Object.assign(searchForm, {
    keyword: '',
    type: '',
    status: '',
    is_pinned: undefined
  })
  handleSearch()
}

// 选择变化
const handleSelectionChange = (selection: Announcement[]) => {
  selectedRows.value = selection
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  pagination.page = 1
  loadAnnouncements()
}

// 页码变化
const handleCurrentChange = (page: number) => {
  pagination.page = page
  loadAnnouncements()
}

// 批量置顶
const batchPin = async () => {
  try {
    // TODO: 调用API批量置顶
    showMessage.success('批量置顶成功')
    selectedRows.value = []
    await loadAnnouncements()
  } catch (error: any) {
    showMessage.error(error.message || '批量置顶失败')
  }
}

// 批量取消置顶
const batchUnpin = async () => {
  try {
    // TODO: 调用API批量取消置顶
    showMessage.success('批量取消置顶成功')
    selectedRows.value = []
    await loadAnnouncements()
  } catch (error: any) {
    showMessage.error(error.message || '批量取消置顶失败')
  }
}

// 批量归档
const batchArchive = async () => {
  try {
    // TODO: 调用API批量归档
    showMessage.success('批量归档成功')
    selectedRows.value = []
    await loadAnnouncements()
  } catch (error: any) {
    showMessage.error(error.message || '批量归档失败')
  }
}

// 批量删除
const batchDelete = async () => {
  try {
    // TODO: 调用API批量删除
    showMessage.success('批量删除成功')
    selectedRows.value = []
    await loadAnnouncements()
  } catch (error: any) {
    showMessage.error(error.message || '批量删除失败')
  }
}

// 加载公告列表
const loadAnnouncements = async () => {
  try {
    loading.value = true
    
    // TODO: 调用API获取公告列表
    // 模拟数据
    announcements.value = [
      {
        id: 1,
        title: '春节放假通知',
        content: '根据国家法定节假日安排...',
        type: 'notice',
        status: 'published',
        priority: 3,
        is_pinned: true,
        view_count: 1234,
        publisher_id: 1,
        published_at: '2024-01-15T08:00:00Z',
        created_at: '2024-01-15T08:00:00Z',
        updated_at: '2024-01-15T08:00:00Z',
        publisher: {
          id: 1,
          username: 'admin',
          real_name: '管理员',
          role: 'admin'
        }
      },
      {
        id: 2,
        title: '紧急停水通知',
        content: '由于水管维修...',
        type: 'urgent',
        status: 'published',
        priority: 5,
        is_pinned: false,
        view_count: 567,
        publisher_id: 1,
        published_at: '2024-01-14T16:30:00Z',
        created_at: '2024-01-14T16:30:00Z',
        updated_at: '2024-01-14T16:30:00Z',
        publisher: {
          id: 1,
          username: 'admin',
          real_name: '管理员',
          role: 'admin'
        }
      }
    ] as Announcement[]
    
    pagination.total = 2
    
  } catch (error: any) {
    console.error('加载公告列表失败:', error)
    showMessage.error(error.message || '加载公告列表失败')
  } finally {
    loading.value = false
  }
}

// 加载统计数据
const loadStats = async () => {
  try {
    // TODO: 调用API获取统计数据
    stats.value = {
      total_count: 156,
      published_count: 120,
      draft_count: 25,
      archived_count: 11,
      total_views: 12345,
      avg_views: 79
    }
  } catch (error: any) {
    console.error('加载统计数据失败:', error)
  }
}

onMounted(() => {
  loadAnnouncements()
  if (hasPermission(['admin', 'staff'])) {
    loadStats()
  }
})
</script>

<style scoped>
.announcement-list-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.header-left h1 {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0 0 8px 0;
}

.header-left p {
  font-size: 14px;
  color: var(--el-text-color-regular);
  margin: 0;
}

.search-section {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  margin-bottom: 24px;
}

.stats-section {
  margin-bottom: 24px;
}

.stat-card {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;
  gap: 16px;
  transition: transform 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-2px);
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 20px;
}

.stat-icon.published {
  background: linear-gradient(135deg, #67C23A, #85CE61);
}

.stat-icon.draft {
  background: linear-gradient(135deg, #909399, #B1B3B8);
}

.stat-icon.views {
  background: linear-gradient(135deg, #409EFF, #66B1FF);
}

.stat-icon.pinned {
  background: linear-gradient(135deg, #F56C6C, #F78989);
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  line-height: 1;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.list-section {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  overflow: hidden;
}

.announcement-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pin-icon {
  flex-shrink: 0;
}

.title-text {
  cursor: pointer;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.title-text:hover {
  color: var(--el-color-primary);
}

.title-text.pinned {
  font-weight: 600;
  color: #f56c6c;
}

.pagination-section {
  padding: 20px;
  display: flex;
  justify-content: center;
}

.batch-actions {
  position: fixed;
  bottom: 20px;
  left: 50%;
  transform: translateX(-50%);
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  padding: 16px 24px;
  display: flex;
  align-items: center;
  gap: 16px;
  z-index: 1000;
}

.batch-info {
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.batch-buttons {
  display: flex;
  gap: 8px;
}

/* 响应式 */
@media (max-width: 768px) {
  .announcement-list-page {
    padding: 16px;
  }
  
  .page-header {
    flex-direction: column;
    gap: 16px;
    align-items: stretch;
  }
  
  .search-section .el-row {
    flex-direction: column;
  }
  
  .search-section .el-col {
    margin-bottom: 12px;
    width: 100%;
  }
  
  .batch-actions {
    left: 16px;
    right: 16px;
    transform: none;
    flex-direction: column;
    gap: 12px;
  }
  
  .batch-buttons {
    justify-content: center;
    flex-wrap: wrap;
  }
}
</style>
