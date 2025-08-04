// 公告详情页面
<template>
  <div class="announcement-detail-page">
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="10" animated />
    </div>
    
    <div v-else-if="announcement" class="announcement-container">
      <!-- 返回按钮 -->
      <div class="back-section">
        <el-button :icon="ArrowLeft" @click="goBack">返回列表</el-button>
      </div>

      <!-- 公告头部 -->
      <div class="announcement-header">
        <div class="header-main">
          <div class="title-section">
            <el-icon v-if="announcement.is_pinned" color="#f56c6c" class="pin-icon">
              <Star />
            </el-icon>
            <h1 class="announcement-title">{{ announcement.title }}</h1>
          </div>
          
          <div class="meta-section">
            <div class="meta-item">
              <el-tag :type="getTypeTag(announcement.type)">
                {{ getTypeName(announcement.type) }}
              </el-tag>
            </div>
            <div class="meta-item">
              <el-icon><User /></el-icon>
              <span>{{ announcement.publisher?.real_name || announcement.publisher?.username }}</span>
            </div>
            <div class="meta-item">
              <el-icon><Calendar /></el-icon>
              <span>{{ formatDate(announcement.published_at || announcement.created_at) }}</span>
            </div>
            <div class="meta-item">
              <el-icon><View /></el-icon>
              <span>{{ announcement.view_count }} 次浏览</span>
            </div>
          </div>
        </div>

        <div class="header-actions" v-if="canEdit">
          <el-button type="primary" :icon="Edit" @click="editAnnouncement">
            编辑
          </el-button>
          <el-button 
            :type="announcement.is_pinned ? 'danger' : 'success'" 
            :icon="Star" 
            @click="togglePin"
          >
            {{ announcement.is_pinned ? '取消置顶' : '置顶' }}
          </el-button>
        </div>
      </div>

      <!-- 公告内容 -->
      <div class="announcement-content">
        <div class="content-body" v-html="announcement.content"></div>
        
        <!-- 附件列表 -->
        <div v-if="announcement.attachments?.length" class="attachments-section">
          <h3>附件</h3>
          <div class="attachment-list">
            <div 
              v-for="(attachment, index) in announcement.attachments" 
              :key="index"
              class="attachment-item"
              @click="downloadAttachment(attachment)"
            >
              <el-icon><Document /></el-icon>
              <span>{{ getFileName(attachment) }}</span>
              <el-icon><Download /></el-icon>
            </div>
          </div>
        </div>

        <!-- 标签 -->
        <div v-if="announcement.tags?.length" class="tags-section">
          <h3>标签</h3>
          <div class="tag-list">
            <el-tag 
              v-for="tag in announcement.tags" 
              :key="tag"
              class="tag-item"
            >
              {{ tag }}
            </el-tag>
          </div>
        </div>
      </div>

      <!-- 相关公告 -->
      <div v-if="relatedAnnouncements.length" class="related-section">
        <h3>相关公告</h3>
        <div class="related-list">
          <div 
            v-for="related in relatedAnnouncements" 
            :key="related.id"
            class="related-item"
            @click="viewRelated(related.id)"
          >
            <div class="related-title">{{ related.title }}</div>
            <div class="related-meta">
              <el-tag size="small" :type="getTypeTag(related.type)">
                {{ getTypeName(related.type) }}
              </el-tag>
              <span class="related-date">{{ formatDate(related.created_at) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <div v-else class="error-container">
      <el-result 
        icon="error" 
        title="公告不存在" 
        sub-title="您访问的公告可能已被删除或不存在"
      >
        <template #extra>
          <el-button type="primary" @click="goBack">返回列表</el-button>
        </template>
      </el-result>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { 
  ArrowLeft, 
  Star, 
  User, 
  Calendar, 
  View, 
  Edit,
  Document,
  Download
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { formatDate } from '@/utils/date'
import { showMessage } from '@/utils/message'
import type { Announcement } from '@/types/announcement'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const loading = ref(true)
const announcement = ref<Announcement | null>(null)
const relatedAnnouncements = ref<Announcement[]>([])

// 计算属性
const canEdit = computed(() => {
  if (!announcement.value) return false
  const userRole = userStore.userInfo?.role
  return userRole && ['admin', 'staff'].includes(userRole)
})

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

// 获取文件名
const getFileName = (url: string) => {
  return url.split('/').pop() || '未知文件'
}

// 返回列表
const goBack = () => {
  router.back()
}

// 编辑公告
const editAnnouncement = () => {
  router.push(`/announcements/edit/${announcement.value?.id}`)
}

// 切换置顶状态
const togglePin = async () => {
  if (!announcement.value) return
  
  try {
    // TODO: 调用API切换置顶状态
    announcement.value.is_pinned = !announcement.value.is_pinned
    showMessage.success(`已${announcement.value.is_pinned ? '置顶' : '取消置顶'}公告`)
  } catch (error: any) {
    showMessage.error(error.message || '操作失败')
  }
}

// 下载附件
const downloadAttachment = (url: string) => {
  window.open(url, '_blank')
}

// 查看相关公告
const viewRelated = (id: number) => {
  router.push(`/announcements/${id}`)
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
        <p>尊敬的业主朋友们：</p>
        <p>根据国家法定节假日安排，结合我司实际情况，现将2024年春节放假安排通知如下：</p>
        <h3>放假时间</h3>
        <p>2024年2月9日（除夕）至2024年2月17日（正月初八），共9天。</p>
        <h3>值班安排</h3>
        <p>放假期间安排专人值班，处理紧急事务：</p>
        <ul>
          <li>值班电话：400-123-4567</li>
          <li>值班时间：8:00-18:00</li>
          <li>紧急情况24小时响应</li>
        </ul>
        <h3>注意事项</h3>
        <ol>
          <li>请各位业主做好安全防范工作</li>
          <li>外出时请关好门窗，关闭水电气阀门</li>
          <li>如有紧急情况，请及时联系值班人员</li>
        </ol>
        <p>祝大家新春快乐，阖家幸福！</p>
        <p style="text-align: right;">物业管理处<br/>2024年1月15日</p>
      `,
      summary: '2024年春节放假通知，放假时间2月9日至17日，共9天。',
      type: 'notice',
      status: 'published',
      priority: 3,
      is_pinned: true,
      view_count: 1234,
      publisher_id: 1,
      attachments: [
        '/uploads/attachments/holiday-schedule.pdf',
        '/uploads/attachments/emergency-contacts.docx'
      ],
      tags: ['放假通知', '春节', '值班安排'],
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
    
    // 加载相关公告
    relatedAnnouncements.value = [
      {
        id: 2,
        title: '春节期间安全提醒',
        type: 'notice',
        created_at: '2024-01-10T10:00:00Z'
      },
      {
        id: 3,
        title: '值班人员联系方式',
        type: 'notice',
        created_at: '2024-01-12T14:00:00Z'
      }
    ] as Announcement[]
    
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
.announcement-detail-page {
  padding: 24px;
  background: #f5f5f5;
  min-height: 100vh;
}

.loading-container,
.error-container {
  background: #fff;
  border-radius: 8px;
  padding: 40px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.announcement-container {
  max-width: 800px;
  margin: 0 auto;
}

.back-section {
  margin-bottom: 24px;
}

.announcement-header {
  background: #fff;
  border-radius: 8px;
  padding: 32px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  margin-bottom: 24px;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.title-section {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.pin-icon {
  font-size: 20px;
  flex-shrink: 0;
}

.announcement-title {
  font-size: 28px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
  line-height: 1.3;
}

.meta-section {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  color: var(--el-text-color-regular);
}

.header-actions {
  display: flex;
  gap: 12px;
  flex-shrink: 0;
}

.announcement-content {
  background: #fff;
  border-radius: 8px;
  padding: 32px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  margin-bottom: 24px;
}

.content-body {
  font-size: 16px;
  line-height: 1.8;
  color: var(--el-text-color-primary);
  margin-bottom: 32px;
}

.content-body h3 {
  font-size: 18px;
  font-weight: 600;
  margin: 24px 0 12px 0;
  color: var(--el-text-color-primary);
}

.content-body p {
  margin-bottom: 16px;
}

.content-body ul,
.content-body ol {
  margin-bottom: 16px;
  padding-left: 24px;
}

.content-body li {
  margin-bottom: 8px;
}

.attachments-section,
.tags-section {
  border-top: 1px solid var(--el-border-color-lighter);
  padding-top: 24px;
  margin-top: 24px;
}

.attachments-section h3,
.tags-section h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0 0 16px 0;
  color: var(--el-text-color-primary);
}

.attachment-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.attachment-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.attachment-item:hover {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tag-item {
  margin: 0;
}

.related-section {
  background: #fff;
  border-radius: 8px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.related-section h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0 0 16px 0;
  color: var(--el-text-color-primary);
}

.related-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.related-item {
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.related-item:hover {
  border-color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}

.related-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  margin-bottom: 8px;
}

.related-meta {
  display: flex;
  align-items: center;
  gap: 12px;
}

.related-date {
  font-size: 13px;
  color: var(--el-text-color-placeholder);
}

/* 响应式 */
@media (max-width: 768px) {
  .announcement-detail-page {
    padding: 16px;
  }
  
  .announcement-header {
    flex-direction: column;
    gap: 20px;
    padding: 24px 20px;
  }
  
  .announcement-title {
    font-size: 22px;
  }
  
  .meta-section {
    gap: 16px;
  }
  
  .header-actions {
    width: 100%;
    justify-content: flex-end;
  }
  
  .announcement-content {
    padding: 24px 20px;
  }
  
  .content-body {
    font-size: 15px;
  }
}
</style>
