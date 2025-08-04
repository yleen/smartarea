# 聊天功能 API 文档

## 概述
智慧物业系统聊天功能支持群聊创建、消息发送、邀请管理等功能。实现了基于角色的权限控制：
- **管理员（物业人员）**：可以创建群聊、邀请用户、管理群成员
- **普通用户**：只能被邀请加入群聊，在群内发送消息

## 认证说明
所有接口（除公开接口外）都需要在请求头中添加JWT令牌：
```
Authorization: Bearer YOUR_JWT_TOKEN
```

## 错误响应格式
```json
{
  "code": 400,
  "message": "错误信息",
  "data": null,
  "timestamp": "2025-07-30T12:00:00Z",
  "trace_id": "uuid"
}
```

---

## 群聊管理

### 1. 创建群聊
**POST** `/api/v1/groups`

**权限要求：** 管理员（admin/manager）

**请求体：**
```json
{
  "name": "物业服务群",
  "description": "小区物业服务官方群，用于发布重要通知和处理业主问题",
  "avatar": "https://example.com/avatar.jpg",
  "type": "official",
  "max_members": 500,
  "community_id": 1,
  "is_public": true
}
```

**请求参数说明：**
- `name` (必填): 群聊名称，1-100字符
- `description` (可选): 群聊描述，最多500字符
- `avatar` (可选): 群聊头像URL，最多255字符
- `type` (必填): 群聊类型，`normal`普通群聊 或 `official`官方群聊
- `max_members` (必填): 最大成员数，2-500人
- `community_id` (可选): 所属社区ID
- `is_public` (可选): 是否公开可见，默认false

**成功响应：**
```json
{
  "code": 201,
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "物业服务群",
    "description": "小区物业服务官方群，用于发布重要通知和处理业主问题",
    "avatar": "https://example.com/avatar.jpg",
    "type": "official",
    "status": 1,
    "max_members": 500,
    "creator_id": 1,
    "community_id": 1,
    "is_public": true,
    "member_count": 1,
    "created_at": "2025-07-30T12:00:00Z",
    "updated_at": "2025-07-30T12:00:00Z",
    "creator": {
      "id": 1,
      "username": "admin",
      "real_name": "系统管理员",
      "avatar": "",
      "role": "admin"
    },
    "my_role": "admin",
    "members": [
      {
        "id": 1,
        "group_id": 1,
        "user_id": 1,
        "role": "admin",
        "status": 1,
        "joined_at": "2025-07-30T12:00:00Z",
        "inviter_id": 0,
        "mute_until": null,
        "user": {
          "id": 1,
          "username": "admin",
          "real_name": "系统管理员",
          "avatar": "",
          "role": "admin"
        }
      }
    ]
  }
}
```

### 2. 获取群聊列表
**GET** `/api/v1/groups`

**权限要求：** 已登录用户

**查询参数：**
```
page=1&page_size=20&keyword=物业&type=official&community_id=1&is_public=true&my_groups=false
```

**参数说明：**
- `page` (可选): 页码，默认1
- `page_size` (可选): 每页数量，默认20，最大100
- `keyword` (可选): 搜索关键词，匹配群名称或描述
- `type` (可选): 群聊类型筛选，`normal` 或 `official`
- `community_id` (可选): 社区ID筛选
- `is_public` (可选): 是否公开筛选
- `my_groups` (可选): 是否只查询我的群聊，默认false

**成功响应：**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "data": [
      {
        "id": 1,
        "name": "物业服务群",
        "description": "小区物业服务官方群",
        "avatar": "https://example.com/avatar.jpg",
        "type": "official",
        "status": 1,
        "max_members": 500,
        "creator_id": 1,
        "community_id": 1,
        "is_public": true,
        "member_count": 3,
        "created_at": "2025-07-30T12:00:00Z",
        "updated_at": "2025-07-30T12:00:00Z",
        "creator": {
          "id": 1,
          "username": "admin",
          "real_name": "系统管理员",
          "avatar": "",
          "role": "admin"
        },
        "my_role": "admin"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20,
    "total_pages": 1
  }
}
```

### 3. 获取群聊详情
**GET** `/api/v1/groups/{id}`

**权限要求：** 已登录用户（必须是群成员或群为公开）

**成功响应：**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "name": "物业服务群",
    "description": "小区物业服务官方群",
    "avatar": "https://example.com/avatar.jpg",
    "type": "official",
    "status": 1,
    "max_members": 500,
    "creator_id": 1,
    "community_id": 1,
    "is_public": true,
    "member_count": 3,
    "created_at": "2025-07-30T12:00:00Z",
    "updated_at": "2025-07-30T12:00:00Z",
    "creator": {
      "id": 1,
      "username": "admin",
      "real_name": "系统管理员",
      "avatar": "",
      "role": "admin"
    },
    "my_role": "member",
    "members": [
      {
        "id": 1,
        "group_id": 1,
        "user_id": 1,
        "role": "admin",
        "status": 1,
        "joined_at": "2025-07-30T12:00:00Z",
        "inviter_id": 0,
        "mute_until": null,
        "user": {
          "id": 1,
          "username": "admin",
          "real_name": "系统管理员",
          "avatar": "",
          "role": "admin"
        }
      }
    ]
  }
}
```

---

## 邀请管理

### 4. 邀请用户加入群聊
**POST** `/api/v1/groups/{id}/invite`

**权限要求：** 群管理员

**请求体：**
```json
{
  "user_ids": [2, 3, 4],
  "message": "邀请您加入我们的物业服务群，方便接收重要通知和交流"
}
```

**请求参数说明：**
- `user_ids` (必填): 被邀请用户ID数组
- `message` (可选): 邀请消息，最多500字符

**成功响应：**
```json
{
  "code": 200,
  "message": "邀请发送成功",
  "data": "邀请发送成功"
}
```

### 5. 获取我的邀请列表
**GET** `/api/v1/invitations`

**权限要求：** 已登录用户

**查询参数：**
```
status=pending
```

**参数说明：**
- `status` (可选): 邀请状态筛选，`pending`待处理、`accepted`已接受、`rejected`已拒绝、`expired`已过期

**成功响应：**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": [
    {
      "id": 1,
      "group_id": 1,
      "inviter_id": 1,
      "invitee_id": 3,
      "status": "pending",
      "message": "邀请您加入我们的物业服务群，方便接收重要通知和交流",
      "expires_at": "2025-08-06T12:00:00Z",
      "created_at": "2025-07-30T12:00:00Z",
      "group": {
        "id": 1,
        "name": "物业服务群",
        "description": "小区物业服务官方群",
        "avatar": "https://example.com/avatar.jpg",
        "type": "official"
      },
      "inviter": {
        "id": 1,
        "username": "admin",
        "real_name": "系统管理员",
        "avatar": "",
        "role": "admin"
      }
    }
  ]
}
```

### 6. 响应群聊邀请
**POST** `/api/v1/invitations/{id}/respond`

**权限要求：** 被邀请用户

**请求体：**
```json
{
  "action": "accept"
}
```

**请求参数说明：**
- `action` (必填): 响应动作，`accept`接受 或 `reject`拒绝

**成功响应：**
```json
{
  "code": 200,
  "message": "接受邀请成功",
  "data": "接受邀请成功"
}
```

---

## 消息管理

### 7. 发送消息
**POST** `/api/v1/groups/{id}/messages`

**权限要求：** 群成员

**请求体：**
```json
{
  "content": "大家好！很高兴加入这个群聊。",
  "message_type": "text",
  "file_url": "",
  "file_name": "",
  "file_size": 0,
  "reply_to_id": 0
}
```

**请求参数说明：**
- `content` (必填): 消息内容，最多2000字符
- `message_type` (必填): 消息类型，`text`文本、`image`图片、`file`文件
- `file_url` (可选): 文件URL，图片或文件消息时必填
- `file_name` (可选): 文件名
- `file_size` (可选): 文件大小（字节）
- `reply_to_id` (可选): 回复的消息ID

**成功响应：**
```json
{
  "code": 201,
  "message": "创建成功",
  "data": {
    "id": 1,
    "group_id": 1,
    "sender_id": 3,
    "content": "大家好！很高兴加入这个群聊。",
    "message_type": "text",
    "file_url": "",
    "file_name": "",
    "file_size": 0,
    "reply_to_id": 0,
    "status": 1,
    "read_count": 0,
    "created_at": "2025-07-30T12:00:00Z",
    "updated_at": "2025-07-30T12:00:00Z",
    "sender": {
      "id": 3,
      "username": "test_user",
      "real_name": "测试用户",
      "avatar": "",
      "role": "user"
    },
    "reply_to": null,
    "is_read": false
  }
}
```

### 8. 获取消息列表
**GET** `/api/v1/groups/{id}/messages`

**权限要求：** 群成员

**查询参数：**
```
page=1&page_size=50&before_time=2025-07-30T12:00:00Z&keyword=大家好
```

**参数说明：**
- `page` (可选): 页码，默认1
- `page_size` (可选): 每页数量，默认50，最大100
- `before_time` (可选): 查询此时间之前的消息，ISO8601格式
- `keyword` (可选): 搜索关键词

**成功响应：**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "data": [
      {
        "id": 3,
        "group_id": 1,
        "sender_id": 3,
        "content": "物业服务很好，点赞！",
        "message_type": "text",
        "file_url": "",
        "file_name": "",
        "file_size": 0,
        "reply_to_id": 0,
        "status": 1,
        "read_count": 1,
        "created_at": "2025-07-30T12:03:00Z",
        "updated_at": "2025-07-30T12:03:00Z",
        "sender": {
          "id": 3,
          "username": "test_user",
          "real_name": "测试用户",
          "avatar": "",
          "role": "user"
        },
        "reply_to": null,
        "is_read": true
      }
    ],
    "total": 3,
    "page": 1,
    "page_size": 50,
    "total_pages": 1,
    "has_more": false
  }
}
```

### 9. 标记消息为已读
**POST** `/api/v1/messages/{id}/read`

**权限要求：** 群成员

**成功响应：**
```json
{
  "code": 200,
  "message": "标记已读成功",
  "data": "标记已读成功"
}
```

---

## 统计信息

### 10. 获取聊天统计
**GET** `/api/v1/groups/stats`

**权限要求：** 已登录用户

**成功响应：**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "total_groups": 3,
    "my_groups": 2,
    "unread_messages": 5,
    "pending_invitations": 1
  }
}
```

**响应字段说明：**
- `total_groups`: 系统总群聊数
- `my_groups`: 我加入的群聊数
- `unread_messages`: 未读消息数
- `pending_invitations`: 待处理邀请数

---

## 权限说明

### 管理员权限（admin/manager）
- ✅ 创建群聊
- ✅ 邀请用户加入群聊
- ✅ 查看所有群聊
- ✅ 发送消息
- ✅ 查看消息历史

### 普通用户权限（user）
- ❌ 无法创建群聊
- ❌ 无法主动邀请他人
- ✅ 接受/拒绝邀请
- ✅ 查看已加入的群聊
- ✅ 发送消息
- ✅ 查看消息历史

### 群管理员权限
- ✅ 邀请新成员
- ✅ 管理群成员（禁言等）
- ✅ 修改群信息

---

## 状态码说明

| 状态码 | 说明 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未认证或token无效 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 使用示例

### 完整流程示例

1. **管理员创建群聊**
```bash
curl -X POST http://localhost:8080/api/v1/groups \
  -H "Authorization: Bearer ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "业主交流群",
    "description": "业主之间日常交流和互助",
    "type": "normal",
    "max_members": 200,
    "is_public": true
  }'
```

2. **管理员邀请用户**
```bash
curl -X POST http://localhost:8080/api/v1/groups/1/invite \
  -H "Authorization: Bearer ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_ids": [2, 3],
    "message": "邀请您加入业主交流群"
  }'
```

3. **用户查看邀请**
```bash
curl -X GET "http://localhost:8080/api/v1/invitations?status=pending" \
  -H "Authorization: Bearer USER_TOKEN"
```

4. **用户接受邀请**
```bash
curl -X POST http://localhost:8080/api/v1/invitations/1/respond \
  -H "Authorization: Bearer USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"action": "accept"}'
```

5. **用户发送消息**
```bash
curl -X POST http://localhost:8080/api/v1/groups/1/messages \
  -H "Authorization: Bearer USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content": "大家好！很高兴加入这个群聊！",
    "message_type": "text"
  }'
```

6. **查看消息列表**
```bash
curl -X GET "http://localhost:8080/api/v1/groups/1/messages?page=1&page_size=20" \
  -H "Authorization: Bearer USER_TOKEN"
```
