import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { getToken } from '@/utils/auth'
import NProgress from 'nprogress'
import 'nprogress/nprogress.css'

// 配置NProgress
NProgress.configure({ showSpinner: false })

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { title: '登录', requiresAuth: false }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { title: '注册', requiresAuth: false }
  },
  {
    path: '/',
    component: () => import('@/layout/Layout.vue'),
    redirect: '/dashboard',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/Dashboard.vue'),
        meta: { title: '仪表盘', icon: 'House' }
      },
      // 公告管理
      {
        path: 'announcements',
        name: 'Announcements',
        component: () => import('@/views/announcements/AnnouncementList.vue'),
        meta: { title: '公告管理', icon: 'Bell' }
      },
      {
        path: 'announcements/:id',
        name: 'AnnouncementDetail',
        component: () => import('@/views/announcements/AnnouncementDetail.vue'),
        meta: { title: '公告详情', hidden: true }
      },
      {
        path: 'announcements/create',
        name: 'CreateAnnouncement',
        component: () => import('@/views/announcements/CreateAnnouncement.vue'),
        meta: { title: '发布公告', hidden: true, roles: ['admin', 'manager'] }
      },
      {
        path: 'announcements/edit/:id',
        name: 'EditAnnouncement',
        component: () => import('@/views/announcements/EditAnnouncement.vue'),
        meta: { title: '编辑公告', hidden: true, roles: ['admin', 'manager'] }
      },
      // 聊天功能
      {
        path: 'chat',
        name: 'Chat',
        component: () => import('@/views/chat/ChatList.vue'),
        meta: { title: '聊天', icon: 'ChatDotSquare' }
      },
      {
        path: 'chat/:id',
        name: 'ChatRoom',
        component: () => import('@/views/chat/ChatRoom.vue'),
        meta: { title: '聊天室', hidden: true }
      },
      // 工单管理
      {
        path: 'work-orders',
        name: 'WorkOrders',
        component: () => import('@/views/work-orders/WorkOrderList.vue'),
        meta: { title: '工单管理', icon: 'Document' }
      },
      {
        path: 'work-orders/create',
        name: 'CreateWorkOrder',
        component: () => import('@/views/work-orders/CreateWorkOrder.vue'),
        meta: { title: '创建工单', hidden: true }
      },
      {
        path: 'work-orders/:id',
        name: 'WorkOrderDetail',
        component: () => import('@/views/work-orders/WorkOrderDetail.vue'),
        meta: { title: '工单详情', hidden: true }
      },
      // 通知中心
      {
        path: 'notifications',
        name: 'Notifications',
        component: () => import('@/views/notifications/NotificationList.vue'),
        meta: { title: '通知中心', icon: 'Message' }
      },
      // 个人中心
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/Profile.vue'),
        meta: { title: '个人中心', icon: 'User' }
      },
      // Mock数据测试页面
      {
        path: 'test/mock',
        name: 'MockTest',
        component: () => import('@/views/test/MockTest.vue'),
        meta: { title: 'Mock测试', icon: 'Tools', hidden: false }
      }
    ]
  },
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/error/403.vue'),
    meta: { title: '权限不足', requiresAuth: false }
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '页面不存在', requiresAuth: false }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/404'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach(async (to, from, next) => {
  NProgress.start()

  // 临时跳过登录验证 - 开发测试用
  const SKIP_AUTH = true // 设置为 false 可恢复正常登录验证
  
  const token = getToken()
  const userStore = useUserStore()

  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - 智慧物业管理系统`
  }

  // 如果开启跳过验证模式
  if (SKIP_AUTH) {
    // 自动设置mock用户信息
    if (!userStore.userInfo) {
      const mockUser = {
        id: 1,
        username: 'admin',
        real_name: '系统管理员',
        phone: '13800138000',
        email: 'admin@property.com',
        role: 'admin' as const,
        avatar: '/avatars/admin.jpg',
        status: 1,
        last_login_at: '2024-01-15T10:30:00Z',
        login_count: 100,
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-15T10:30:00Z'
      }
      // 直接设置用户信息
      userStore.userInfo = mockUser
    }
    
    // 直接放行，跳过所有登录验证
    next()
    return
  }

  // 正常的登录验证逻辑（当 SKIP_AUTH = false 时执行）
  // 如果是登录页面且已登录，重定向到首页
  if (to.path === '/login' && token) {
    next('/')
    return
  }

  // 如果不需要认证，直接放行
  if (to.meta.requiresAuth === false) {
    next()
    return
  }

  // 检查是否有token
  if (!token) {
    next('/login')
    return
  }

  // 检查用户信息
  if (!userStore.userInfo) {
    try {
      await userStore.getUserInfo()
    } catch (error) {
      // 获取用户信息失败，可能token过期
      userStore.logout()
      next('/login')
      return
    }
  }

  // 检查权限
  if (to.meta.roles && Array.isArray(to.meta.roles)) {
    const userRole = userStore.userInfo?.role
    if (!userRole || !to.meta.roles.includes(userRole)) {
      next('/403')
      return
    }
  }

  next()
})

router.afterEach(() => {
  NProgress.done()
})

export default router
