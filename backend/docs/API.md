# API 接口文档

## 认证接口

### 1. 用户注册
**POST** `/api/v1/auth/register`

**请求体:**
```json
{
  "username": "newuser",
  "email": "user@example.com",
  "phone": "13800138000",
  "password": "password123",
  "real_name": "张三"
}
```

**响应:**
```json
{
  "code": 201,
  "message": "created",
  "data": {
    "id": 1,
    "username": "newuser",
    "email": "user@example.com",
    "phone": "13800138000",
    "avatar": "",
    "real_name": "张三",
    "role": "user",
    "status": 1,
    "last_login_at": null,
    "login_count": 0,
    "created_at": "2025-07-30T10:00:00Z"
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 2. 用户登录
**POST** `/api/v1/auth/login`

**请求体:**
```json
{
  "username": "admin",
  "password": "password123"
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 86400,
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "phone": "",
      "avatar": "",
      "real_name": "系统管理员",
      "role": "admin",
      "status": 1,
      "last_login_at": "2025-07-30T10:00:00Z",
      "login_count": 1,
      "created_at": "2025-07-30T09:00:00Z"
    }
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 3. 获取当前用户信息
**GET** `/api/v1/auth/profile`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com",
    "phone": "",
    "avatar": "",
    "real_name": "系统管理员",
    "role": "admin",
    "status": 1,
    "last_login_at": "2025-07-30T10:00:00Z",
    "login_count": 1,
    "created_at": "2025-07-30T09:00:00Z"
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 4. 更新用户信息
**PUT** `/api/v1/auth/profile`

**请求头:**
```
Authorization: Bearer <token>
```

**请求体:**
```json
{
  "email": "newemail@example.com",
  "phone": "13800138001",
  "real_name": "新姓名",
  "avatar": "http://example.com/avatar.jpg"
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "admin",
    "email": "newemail@example.com",
    "phone": "13800138001",
    "avatar": "http://example.com/avatar.jpg",
    "real_name": "新姓名",
    "role": "admin",
    "status": 1,
    "last_login_at": "2025-07-30T10:00:00Z",
    "login_count": 1,
    "created_at": "2025-07-30T09:00:00Z"
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 5. 修改密码
**POST** `/api/v1/auth/change-password`

**请求头:**
```
Authorization: Bearer <token>
```

**请求体:**
```json
{
  "old_password": "oldpassword123",
  "new_password": "newpassword123"
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": null,
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 6. 用户登出
**POST** `/api/v1/auth/logout`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "登出成功"
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

## 用户管理接口（管理员权限）

### 7. 获取用户列表
**GET** `/api/v1/users?page=1&page_size=20&keyword=admin&status=1`

**请求头:**
```
Authorization: Bearer <admin_token>
```

**查询参数:**
- `page`: 页码，默认1
- `page_size`: 每页数量，默认20，最大100
- `keyword`: 关键词搜索（用户名、邮箱、真实姓名）
- `status`: 状态筛选（0:禁用, 1:正常）

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "username": "admin",
        "email": "admin@example.com",
        "phone": "",
        "avatar": "",
        "real_name": "系统管理员",
        "role": "admin",
        "status": 1,
        "last_login_at": "2025-07-30T10:00:00Z",
        "login_count": 1,
        "created_at": "2025-07-30T09:00:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 20,
    "pages": 1
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 8. 获取指定用户信息
**GET** `/api/v1/users/{id}`

**请求头:**
```
Authorization: Bearer <admin_token>
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com",
    "phone": "",
    "avatar": "",
    "real_name": "系统管理员",
    "role": "admin",
    "status": 1,
    "last_login_at": "2025-07-30T10:00:00Z",
    "login_count": 1,
    "created_at": "2025-07-30T09:00:00Z"
  },
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

### 9. 更新用户状态
**PUT** `/api/v1/users/{id}/status`

**请求头:**
```
Authorization: Bearer <admin_token>
```

**请求体:**
```json
{
  "status": 0
}
```

**响应:**
```json
{
  "code": 200,
  "message": "success",
  "data": null,
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

## 工单管理接口

### 1. 创建工单
**POST** `/api/v1/work-orders`

**请求头:**
```
Authorization: Bearer <token>
```

**请求体:**
```json
{
  "title": "电梯故障报修",
  "description": "1号楼电梯停运，按键无反应，请尽快安排维修人员检查",
  "type": "maintenance",
  "priority": 5,
  "category": "电梯",
  "location": "1号楼",
  "contact_phone": "13800138001",
  "expected_time": "2025-07-30T18:00:00Z",
  "community_id": 1,
  "attachments": ["image1.jpg", "image2.jpg"],
  "tags": ["紧急", "电梯"],
  "urgent_level": 3,
  "estimated_hours": 2.0
}
```

**响应:**
```json
{
  "code": 200,
  "message": "工单创建成功",
  "data": {
    "id": 1,
    "title": "电梯故障报修",
    "description": "1号楼电梯停运，按键无反应，请尽快安排维修人员检查",
    "type": "maintenance",
    "priority": 5,
    "status": "pending",
    "category": "电梯",
    "location": "1号楼",
    "contact_phone": "13800138001",
    "expected_time": "2025-07-30T18:00:00Z",
    "creator_id": 3,
    "assignee_id": 2,
    "community_id": 1,
    "attachments": ["image1.jpg", "image2.jpg"],
    "tags": ["紧急", "电梯"],
    "urgent_level": 3,
    "estimated_hours": 2.0,
    "actual_hours": null,
    "closed_at": null,
    "completed_at": null,
    "created_at": "2025-07-30T10:00:00Z",
    "updated_at": "2025-07-30T10:00:00Z",
    "creator": {
      "id": 3,
      "username": "test_user",
      "real_name": "测试用户",
      "avatar": "",
      "role": "user"
    },
    "assignee": {
      "id": 2,
      "username": "manager",
      "real_name": "物业经理",
      "avatar": "",
      "role": "manager"
    },
    "comments": [],
    "recent_logs": []
  }
}
```

### 2. 获取工单列表
**GET** `/api/v1/work-orders`

**请求头:**
```
Authorization: Bearer <token>
```

**查询参数:**
- `page`: 页码（默认1）
- `page_size`: 每页数量（默认10，最大100）
- `keyword`: 关键词搜索
- `type`: 工单类型（maintenance,complaint,suggestion,cleaning,security,other）
- `status`: 工单状态（pending,processing,completed,rejected,closed）
- `category`: 工单分类
- `priority`: 优先级（1-5）
- `creator_id`: 创建者ID
- `assignee_id`: 分配人ID
- `community_id`: 社区ID
- `urgent_level`: 紧急程度（1-3）
- `start_date`: 开始日期（YYYY-MM-DD）
- `end_date`: 结束日期（YYYY-MM-DD）
- `my_work_orders`: 我的工单（true/false）
- `assigned_to_me`: 分配给我的工单（true/false）

**响应:**
```json
{
  "code": 200,
  "message": "获取工单列表成功",
  "data": {
    "data": [
      {
        "id": 1,
        "title": "电梯故障报修",
        "type": "maintenance",
        "priority": 5,
        "status": "processing",
        "category": "电梯",
        "location": "1号楼",
        "creator_id": 3,
        "assignee_id": 2,
        "urgent_level": 3,
        "estimated_hours": 2.0,
        "created_at": "2025-07-30T10:00:00Z",
        "updated_at": "2025-07-30T10:30:00Z",
        "creator": {
          "id": 3,
          "username": "test_user",
          "real_name": "测试用户",
          "avatar": "",
          "role": "user"
        },
        "assignee": {
          "id": 2,
          "username": "manager",
          "real_name": "物业经理",
          "avatar": "",
          "role": "manager"
        },
        "comment_count": 2
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 10,
    "total_pages": 1
  }
}
```

### 3. 获取工单详情
**GET** `/api/v1/work-orders/{id}`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "获取工单详情成功",
  "data": {
    "id": 1,
    "title": "电梯故障报修",
    "description": "1号楼电梯停运，按键无反应，请尽快安排维修人员检查",
    "type": "maintenance",
    "priority": 5,
    "status": "processing",
    "category": "电梯",
    "location": "1号楼",
    "contact_phone": "13800138001",
    "expected_time": "2025-07-30T18:00:00Z",
    "creator_id": 3,
    "assignee_id": 2,
    "community_id": 1,
    "attachments": ["image1.jpg", "image2.jpg"],
    "tags": ["紧急", "电梯"],
    "urgent_level": 3,
    "estimated_hours": 2.0,
    "actual_hours": null,
    "closed_at": null,
    "completed_at": null,
    "created_at": "2025-07-30T10:00:00Z",
    "updated_at": "2025-07-30T10:30:00Z",
    "creator": {
      "id": 3,
      "username": "test_user",
      "real_name": "测试用户",
      "avatar": "",
      "role": "user"
    },
    "assignee": {
      "id": 2,
      "username": "manager",
      "real_name": "物业经理",
      "avatar": "",
      "role": "manager"
    },
    "comments": [
      {
        "id": 1,
        "work_order_id": 1,
        "user_id": 2,
        "content": "已安排维修师傅前往现场检查，预计今天下午完成修复",
        "comment_type": "comment",
        "is_internal": false,
        "attachments": [],
        "created_at": "2025-07-30T10:15:00Z",
        "updated_at": "2025-07-30T10:15:00Z",
        "user": {
          "id": 2,
          "username": "manager",
          "real_name": "物业经理",
          "avatar": "",
          "role": "manager"
        }
      }
    ],
    "recent_logs": [
      {
        "id": 1,
        "work_order_id": 1,
        "user_id": 3,
        "action": "create",
        "old_value": null,
        "new_value": null,
        "description": "创建了工单",
        "created_at": "2025-07-30T10:00:00Z",
        "user": {
          "id": 3,
          "username": "test_user",
          "real_name": "测试用户",
          "avatar": "",
          "role": "user"
        }
      }
    ]
  }
}
```

### 4. 分配工单
**PUT** `/api/v1/work-orders/{id}/assign`

**请求头:**
```
Authorization: Bearer <token>
```

**权限:** 管理员或经理

**请求体:**
```json
{
  "assignee_id": 2,
  "note": "分配给维修部门处理"
}
```

**响应:**
```json
{
  "code": 200,
  "message": "工单分配成功",
  "data": null
}
```

### 5. 更新工单状态
**PUT** `/api/v1/work-orders/{id}/status`

**请求头:**
```
Authorization: Bearer <token>
```

**请求体:**
```json
{
  "status": "completed",
  "note": "已完成维修，电梯恢复正常运行",
  "actual_hours": 1.5
}
```

**响应:**
```json
{
  "code": 200,
  "message": "工单状态更新成功",
  "data": null
}
```

### 6. 添加工单评论
**POST** `/api/v1/work-orders/{id}/comments`

**请求头:**
```
Authorization: Bearer <token>
```

**请求体:**
```json
{
  "content": "维修已完成，感谢及时处理",
  "comment_type": "comment",
  "is_internal": false,
  "attachments": ["after_repair.jpg"]
}
```

**响应:**
```json
{
  "code": 200,
  "message": "评论创建成功",
  "data": {
    "id": 2,
    "work_order_id": 1,
    "user_id": 3,
    "content": "维修已完成，感谢及时处理",
    "comment_type": "comment",
    "is_internal": false,
    "attachments": ["after_repair.jpg"],
    "created_at": "2025-07-30T14:00:00Z",
    "updated_at": "2025-07-30T14:00:00Z",
    "user": {
      "id": 3,
      "username": "test_user",
      "real_name": "测试用户",
      "avatar": "",
      "role": "user"
    }
  }
}
```

### 7. 获取工单统计
**GET** `/api/v1/work-orders/stats`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "获取工单统计成功",
  "data": {
    "total_count": 10,
    "pending_count": 3,
    "processing_count": 4,
    "completed_count": 2,
    "rejected_count": 0,
    "closed_count": 1,
    "my_created_count": 5,
    "assigned_to_me": 8,
    "avg_process_time": 2.5,
    "completion_rate": 70.0
  }
}
```

### 8. 获取工单通知
**GET** `/api/v1/work-orders/notifications`

**请求头:**
```
Authorization: Bearer <token>
```

**查询参数:**
- `unread_only`: 仅未读通知（true/false，默认false）

**响应:**
```json
{
  "code": 200,
  "message": "获取工单通知成功",
  "data": [
    {
      "id": 1,
      "work_order_id": 1,
      "user_id": 2,
      "type": "assigned",
      "title": "新工单分配",
      "content": "您有新的工单需要处理：电梯故障报修",
      "is_read": false,
      "read_at": null,
      "created_at": "2025-07-30T10:00:00Z",
      "work_order": {
        "id": 1,
        "title": "电梯故障报修",
        "type": "maintenance",
        "status": "pending",
        "priority": 5
      }
    }
  ]
}
```

### 9. 标记通知为已读
**PUT** `/api/v1/work-orders/notifications/{id}/read`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:**
```json
{
  "code": 200,
  "message": "通知已标记为已读",
  "data": null
}
```

## 权限说明

### 角色类型
- `admin`: 系统管理员，拥有所有权限
- `manager`: 物业经理，拥有部分管理权限
- `user`: 普通用户，只能管理自己的信息

### 权限控制
- 公开接口：注册、登录
- 认证接口：需要有效的JWT token
- 管理员接口：需要admin角色
- 经理权限接口：需要admin或manager角色

### JWT Token
- 在请求头中使用 `Authorization: Bearer <token>` 格式
- Token包含用户ID、用户名、邮箱、角色等信息
- Token默认有效期24小时
- 可以实现token刷新机制

## 错误码说明

- `200`: 成功
- `201`: 创建成功
- `400`: 请求参数错误
- `401`: 未认证或token无效
- `403`: 权限不足
- `404`: 资源不存在
- `500`: 服务器内部错误

## 测试账号

默认测试账号密码都是：`password`

- 管理员：`admin` / `password`
- 经理：`manager` / `password`
- 用户：`test_user` / `password`
