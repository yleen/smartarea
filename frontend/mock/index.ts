// Mock数据配置
import { MockMethod } from 'vite-plugin-mock'

// 用户mock数据
const users = [
  {
    id: 1,
    username: 'admin',
    real_name: '系统管理员',
    phone: '13800138000',
    email: 'admin@property.com',
    role: 'admin',
    avatar: '/avatars/admin.jpg',
    community_id: 1,
    address: '阳光花园1号楼101',
    gender: 'male',
    birth_date: '1985-06-15',
    bio: '系统管理员，负责整体系统管理和维护',
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-15T10:30:00Z'
  },
  {
    id: 2,
    username: 'manager',
    real_name: '李经理',
    phone: '13800138001',
    email: 'manager@property.com',
    role: 'manager',
    avatar: '/avatars/manager.jpg',
    community_id: 1,
    address: '',
    gender: 'male',
    birth_date: '1980-03-20',
    bio: '物业经理，负责日常管理工作',
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-15T10:30:00Z'
  },
  {
    id: 3,
    username: 'resident001',
    real_name: '张三',
    phone: '13800138002',
    email: 'zhangsan@email.com',
    role: 'resident',
    avatar: '/avatars/resident1.jpg',
    community_id: 1,
    address: '阳光花园2号楼201',
    gender: 'male',
    birth_date: '1990-08-10',
    bio: '业主，居住在阳光花园',
    created_at: '2024-01-02T00:00:00Z',
    updated_at: '2024-01-15T10:30:00Z'
  },
  {
    id: 4,
    username: 'resident002',
    real_name: '李四',
    phone: '13800138003',
    email: 'lisi@email.com',
    role: 'resident',
    avatar: '/avatars/resident2.jpg',
    community_id: 2,
    address: '绿城小区3号楼301',
    gender: 'female',
    birth_date: '1988-12-05',
    bio: '业主，关注社区建设',
    created_at: '2024-01-03T00:00:00Z',
    updated_at: '2024-01-15T10:30:00Z'
  }
]

// 社区mock数据
const communities = [
  {
    id: 1,
    name: '阳光花园',
    address: '北京市朝阳区阳光街123号',
    buildings: 12,
    units: 360,
    manager_id: 2,
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 2,
    name: '绿城小区',
    address: '北京市海淀区绿城路456号',
    buildings: 8,
    units: 240,
    manager_id: 2,
    created_at: '2024-01-01T00:00:00Z'
  },
  {
    id: 3,
    name: '华府世家',
    address: '北京市西城区华府大道789号',
    buildings: 15,
    units: 450,
    manager_id: 2,
    created_at: '2024-01-01T00:00:00Z'
  }
]

// 公告mock数据
const announcements = [
  {
    id: 1,
    title: '春节放假通知',
    content: '<p>尊敬的业主：</p><p>根据国家法定节假日安排，物业服务中心春节放假时间为2024年2月10日至2月17日，共8天。</p><p>放假期间，如遇紧急情况，请拨打24小时值班电话：400-123-4567</p><p>祝大家新春快乐！</p>',
    type: 'notice',
    status: 'published',
    priority: 'high',
    author_id: 2,
    community_ids: [1, 2, 3],
    tags: ['放假通知', '春节'],
    attachments: [],
    view_count: 156,
    like_count: 23,
    is_pinned: true,
    published_at: '2024-01-20T10:00:00Z',
    created_at: '2024-01-20T09:30:00Z',
    updated_at: '2024-01-20T10:00:00Z'
  },
  {
    id: 2,
    title: '电梯维护保养通知',
    content: '<p>各位业主：</p><p>为确保电梯安全运行，我们将于2024年1月25日（周四）上午9:00-12:00对1号楼所有电梯进行定期维护保养。</p><p>维护期间电梯暂停使用，请合理安排出行时间，给您带来的不便敬请谅解。</p>',
    type: 'maintenance',
    status: 'published',
    priority: 'medium',
    author_id: 2,
    community_ids: [1],
    tags: ['电梯维护', '暂停服务'],
    attachments: [
      {
        name: '电梯维护计划.pdf',
        url: '/files/elevator-maintenance.pdf',
        size: 1024000
      }
    ],
    view_count: 89,
    like_count: 12,
    is_pinned: false,
    published_at: '2024-01-22T14:30:00Z',
    created_at: '2024-01-22T14:00:00Z',
    updated_at: '2024-01-22T14:30:00Z'
  },
  {
    id: 3,
    title: '社区文化活动邀请',
    content: '<p>亲爱的邻居们：</p><p>为丰富社区文化生活，增进邻里感情，我们将举办"邻里和谐·温暖社区"文化活动。</p><p><strong>活动时间：</strong>2024年2月3日（周六）下午2:00-5:00</p><p><strong>活动地点：</strong>社区活动中心</p><p><strong>活动内容：</strong>文艺表演、游戏互动、茶话会等</p><p>欢迎大家踊跃参加！</p>',
    type: 'activity',
    status: 'published',
    priority: 'low',
    author_id: 2,
    community_ids: [1, 2],
    tags: ['社区活动', '文化娱乐'],
    attachments: [],
    view_count: 234,
    like_count: 45,
    is_pinned: false,
    published_at: '2024-01-18T16:00:00Z',
    created_at: '2024-01-18T15:30:00Z',
    updated_at: '2024-01-18T16:00:00Z'
  }
]

// 工单mock数据
const workOrders = [
  {
    id: 1,
    title: '卫生间水龙头漏水',
    description: '主卧卫生间洗手台水龙头漏水严重，影响正常使用，请尽快安排维修。',
    category: 'plumbing',
    priority: 'high',
    status: 'processing',
    resident_id: 3,
    assigned_staff_id: 5,
    community_id: 1,
    building: '2号楼',
    unit: '201',
    contact_phone: '13800138002',
    attachments: [
      {
        name: '漏水照片1.jpg',
        url: '/uploads/leak1.jpg',
        size: 512000
      },
      {
        name: '漏水照片2.jpg',
        url: '/uploads/leak2.jpg',
        size: 489000
      }
    ],
    processing_records: [
      {
        id: 1,
        content: '已收到工单，正在安排维修人员',
        operator_id: 5,
        created_at: '2024-01-15T10:30:00Z'
      },
      {
        id: 2,
        content: '维修人员已到达现场，开始检查',
        operator_id: 5,
        created_at: '2024-01-15T14:00:00Z'
      }
    ],
    created_at: '2024-01-15T09:00:00Z',
    updated_at: '2024-01-15T14:00:00Z'
  },
  {
    id: 2,
    title: '楼道灯不亮',
    description: '3楼楼道灯已经不亮两天了，晚上上下楼很不方便，请帮忙更换。',
    category: 'electrical',
    priority: 'medium',
    status: 'pending',
    resident_id: 4,
    assigned_staff_id: null,
    community_id: 2,
    building: '3号楼',
    unit: '301',
    contact_phone: '13800138003',
    attachments: [],
    processing_records: [],
    created_at: '2024-01-16T08:30:00Z',
    updated_at: '2024-01-16T08:30:00Z'
  },
  {
    id: 3,
    title: '空调噪音问题',
    description: '邻居家空调外机噪音很大，特别是晚上，严重影响休息，希望能协调解决。',
    category: 'noise',
    priority: 'medium',
    status: 'completed',
    resident_id: 3,
    assigned_staff_id: 5,
    community_id: 1,
    building: '2号楼',
    unit: '201',
    contact_phone: '13800138002',
    attachments: [],
    processing_records: [
      {
        id: 3,
        content: '已联系相关业主，协调解决噪音问题',
        operator_id: 5,
        created_at: '2024-01-10T11:00:00Z'
      },
      {
        id: 4,
        content: '问题已解决，业主表示满意',
        operator_id: 5,
        created_at: '2024-01-12T16:30:00Z'
      }
    ],
    completed_at: '2024-01-12T16:30:00Z',
    created_at: '2024-01-10T09:15:00Z',
    updated_at: '2024-01-12T16:30:00Z'
  }
]

// 通知mock数据
const notifications = [
  {
    id: 1,
    title: '工单状态更新',
    content: '您提交的工单"卫生间水龙头漏水"状态已更新为"处理中"',
    type: 'work_order',
    status: 'unread',
    user_id: 3,
    related_id: 1,
    created_at: '2024-01-15T14:00:00Z'
  },
  {
    id: 2,
    title: '新公告发布',
    content: '社区发布了新公告"电梯维护保养通知"，请及时查看',
    type: 'announcement',
    status: 'read',
    user_id: 3,
    related_id: 2,
    created_at: '2024-01-22T14:30:00Z'
  },
  {
    id: 3,
    title: '系统消息',
    content: '您的个人信息已更新成功',
    type: 'system',
    status: 'read',
    user_id: 3,
    related_id: null,
    created_at: '2024-01-20T16:45:00Z'
  },
  {
    id: 4,
    title: '聊天消息',
    content: '李经理向您发送了一条消息',
    type: 'chat',
    status: 'unread',
    user_id: 3,
    related_id: 1,
    created_at: '2024-01-23T11:20:00Z'
  }
]

// 聊天消息mock数据
const chatMessages = [
  {
    id: 1,
    content: '您好，关于您提交的维修工单，我们已经安排师傅明天上午过去处理',
    sender_id: 2,
    receiver_id: 3,
    type: 'text',
    status: 'read',
    created_at: '2024-01-23T11:20:00Z'
  },
  {
    id: 2,
    content: '好的，谢谢！大约什么时间？',
    sender_id: 3,
    receiver_id: 2,
    type: 'text',
    status: 'read',
    created_at: '2024-01-23T11:25:00Z'
  },
  {
    id: 3,
    content: '上午9-10点之间，师傅会提前联系您的',
    sender_id: 2,
    receiver_id: 3,
    type: 'text',
    status: 'read',
    created_at: '2024-01-23T11:27:00Z'
  }
]

// 统计数据mock
const statistics = {
  dashboard: {
    announcements: {
      total: 15,
      published: 12,
      draft: 3,
      thisMonth: 5
    },
    workOrders: {
      total: 45,
      pending: 8,
      processing: 12,
      completed: 25,
      thisMonth: 15
    },
    users: {
      total: 120,
      residents: 100,
      staff: 15,
      managers: 3,
      admins: 2,
      activeThisMonth: 85
    },
    communities: {
      total: 3,
      buildings: 35,
      units: 1050
    }
  }
}

export default [
  // 用户认证相关
  {
    url: '/api/v1/auth/login',
    method: 'post',
    response: ({ body }) => {
      const { username, password } = body
      const user = users.find(u => 
        (u.username === username || u.phone === username || u.email === username) && 
        password === '123456' // 简单的密码验证
      )
      
      if (user) {
        return {
          code: 200,
          message: '登录成功',
          data: {
            token: 'mock-token-' + user.id,
            user: user
          }
        }
      } else {
        return {
          code: 401,
          message: '用户名或密码错误'
        }
      }
    }
  },
  
  {
    url: '/api/v1/auth/logout',
    method: 'post',
    response: () => ({
      code: 200,
      message: '退出成功'
    })
  },
  
  {
    url: '/api/v1/auth/user-info',
    method: 'get',
    response: ({ headers }) => {
      const token = headers.authorization?.replace('Bearer ', '')
      const userId = token?.replace('mock-token-', '')
      const user = users.find(u => u.id === Number(userId))
      
      if (user) {
        return {
          code: 200,
          message: '获取成功',
          data: user
        }
      } else {
        return {
          code: 401,
          message: '未授权'
        }
      }
    }
  },
  
  // 社区相关
  {
    url: '/api/v1/communities',
    method: 'get',
    response: () => ({
      code: 200,
      message: '获取成功',
      data: communities
    })
  },
  
  // 公告相关
  {
    url: '/api/v1/announcements',
    method: 'get',
    response: ({ query }) => {
      let result = [...announcements]
      
      // 分页处理
      const page = Number(query.page) || 1
      const pageSize = Number(query.pageSize) || 10
      const start = (page - 1) * pageSize
      const end = start + pageSize
      
      // 筛选处理
      if (query.type) {
        result = result.filter(item => item.type === query.type)
      }
      if (query.status) {
        result = result.filter(item => item.status === query.status)
      }
      if (query.keyword) {
        result = result.filter(item => 
          item.title.includes(query.keyword) || 
          item.content.includes(query.keyword)
        )
      }
      
      return {
        code: 200,
        message: '获取成功',
        data: {
          list: result.slice(start, end),
          total: result.length,
          page: page,
          pageSize: pageSize
        }
      }
    }
  },
  
  {
    url: '/api/v1/announcements/:id',
    method: 'get',
    response: ({ query }) => {
      const id = Number(query.id)
      const announcement = announcements.find(item => item.id === id)
      
      if (announcement) {
        return {
          code: 200,
          message: '获取成功',
          data: announcement
        }
      } else {
        return {
          code: 404,
          message: '公告不存在'
        }
      }
    }
  },
  
  {
    url: '/api/v1/announcements',
    method: 'post',
    response: ({ body }) => {
      const newAnnouncement = {
        id: announcements.length + 1,
        ...body,
        author_id: 2,
        view_count: 0,
        like_count: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }
      announcements.unshift(newAnnouncement)
      
      return {
        code: 201,
        message: '创建成功',
        data: newAnnouncement
      }
    }
  },
  
  // 工单相关
  {
    url: '/api/v1/work-orders',
    method: 'get',
    response: ({ query }) => {
      let result = [...workOrders]
      
      // 分页处理
      const page = Number(query.page) || 1
      const pageSize = Number(query.pageSize) || 10
      const start = (page - 1) * pageSize
      const end = start + pageSize
      
      // 筛选处理
      if (query.status) {
        result = result.filter(item => item.status === query.status)
      }
      if (query.category) {
        result = result.filter(item => item.category === query.category)
      }
      if (query.priority) {
        result = result.filter(item => item.priority === query.priority)
      }
      
      return {
        code: 200,
        message: '获取成功',
        data: {
          list: result.slice(start, end),
          total: result.length,
          page: page,
          pageSize: pageSize
        }
      }
    }
  },
  
  {
    url: '/api/v1/work-orders/:id',
    method: 'get',
    response: ({ query }) => {
      const id = Number(query.id)
      const workOrder = workOrders.find(item => item.id === id)
      
      if (workOrder) {
        return {
          code: 200,
          message: '获取成功',
          data: workOrder
        }
      } else {
        return {
          code: 404,
          message: '工单不存在'
        }
      }
    }
  },
  
  {
    url: '/api/v1/work-orders',
    method: 'post',
    response: ({ body }) => {
      const newWorkOrder = {
        id: workOrders.length + 1,
        ...body,
        status: 'pending',
        assigned_staff_id: null,
        processing_records: [],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }
      workOrders.unshift(newWorkOrder)
      
      return {
        code: 201,
        message: '创建成功',
        data: newWorkOrder
      }
    }
  },
  
  // 通知相关
  {
    url: '/api/v1/notifications',
    method: 'get',
    response: ({ query }) => {
      let result = [...notifications]
      
      // 分页处理
      const page = Number(query.page) || 1
      const pageSize = Number(query.pageSize) || 10
      const start = (page - 1) * pageSize
      const end = start + pageSize
      
      // 筛选处理
      if (query.type) {
        result = result.filter(item => item.type === query.type)
      }
      if (query.status) {
        result = result.filter(item => item.status === query.status)
      }
      
      return {
        code: 200,
        message: '获取成功',
        data: {
          list: result.slice(start, end),
          total: result.length,
          page: page,
          pageSize: pageSize,
          unreadCount: result.filter(item => item.status === 'unread').length
        }
      }
    }
  },
  
  // 聊天相关
  {
    url: '/api/v1/chat/messages',
    method: 'get',
    response: ({ query }) => {
      let result = [...chatMessages]
      
      if (query.userId) {
        const userId = Number(query.userId)
        result = result.filter(item => 
          item.sender_id === userId || item.receiver_id === userId
        )
      }
      
      return {
        code: 200,
        message: '获取成功',
        data: result
      }
    }
  },
  
  {
    url: '/api/v1/chat/users',
    method: 'get',
    response: () => ({
      code: 200,
      message: '获取成功',
      data: users.map(user => ({
        id: user.id,
        username: user.username,
        real_name: user.real_name,
        avatar: user.avatar,
        role: user.role,
        online: Math.random() > 0.5 // 随机在线状态
      }))
    })
  },
  
  // 统计数据
  {
    url: '/api/v1/statistics/dashboard',
    method: 'get',
    response: () => ({
      code: 200,
      message: '获取成功',
      data: statistics.dashboard
    })
  },
  
  // 文件上传
  {
    url: '/api/v1/upload',
    method: 'post',
    response: () => ({
      code: 200,
      message: '上传成功',
      data: {
        url: '/uploads/' + Date.now() + '.jpg',
        name: 'uploaded-file.jpg',
        size: Math.floor(Math.random() * 1000000)
      }
    })
  }
] as MockMethod[]
