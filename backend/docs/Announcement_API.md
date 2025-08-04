# 公告系统 API 文档

## 概述

公告系统支持管理员（物业）发布、编辑、删除公告，普通用户可以查看公告。系统包含公告分类、优先级、置顶、小区关联、浏览统计等功能。

## 权限说明

- **公开接口**: 无需认证，所有人可访问
- **用户接口**: 需要JWT认证
- **管理员接口**: 需要admin或manager角色

## 公开接口（无需认证）

### 1. 获取公开公告列表
**GET** `/api/v1/public/announcements`

**查询参数:**
- `page`: 页码，默认1
- `page_size`: 每页数量，默认20

**响应示例:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "重要通知：小区停水通知",
        "summary": "小区将于明日停水，请提前储水",
        "type": "urgent",
        "status": 1,
        "priority": 2,
        "publish_at": "2025-07-30T10:00:00Z",
        "view_count": 150,
        "is_top": true,
        "author": {
          "id": 1,
          "username": "admin",
          "real_name": "系统管理员",
          "role": "admin"
        },
        "community": {
          "id": 1,
          "name": "示例小区A"
        },
        "tags": ["停水", "通知", "紧急"],
        "created_at": "2025-07-30T09:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20,
    "pages": 1
  }
}
```

### 2. 获取公开公告详情
**GET** `/api/v1/public/announcements/{id}`

**响应示例:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "title": "重要通知：小区停水通知",
    "content": "尊敬的业主：\n\n因市政管网维修，本小区将于明日上午8:00-18:00停水...",
    "summary": "小区将于明日停水，请提前储水",
    "type": "urgent",
    "status": 1,
    "priority": 2,
    "publish_at": "2025-07-30T10:00:00Z",
    "expire_at": null,
    "view_count": 150,
    "is_top": true,
    "author_id": 1,
    "author": {
      "id": 1,
      "username": "admin",
      "real_name": "系统管理员",
      "role": "admin"
    },
    "community_id": 1,
    "community": {
      "id": 1,
      "name": "示例小区A"
    },
    "tags": ["停水", "通知", "紧急"],
    "attachments": [],
    "created_at": "2025-07-30T09:00:00Z",
    "updated_at": "2025-07-30T09:00:00Z"
  }
}
```

## 用户接口（需要认证）

### 3. 获取公告列表
**GET** `/api/v1/announcements`

**请求头:**
```
Authorization: Bearer <token>
```

**查询参数:**
- `page`: 页码，默认1
- `page_size`: 每页数量，默认20，最大100
- `keyword`: 关键词搜索
- `type`: 公告类型 (normal/urgent/notice)
- `priority`: 优先级 (0/1/2)
- `is_top`: 是否置顶 (true/false)
- `community_id`: 小区ID
- `tag`: 标签筛选
- `start_date`: 开始日期 (YYYY-MM-DD)
- `end_date`: 结束日期 (YYYY-MM-DD)

**响应:** 同公开接口，但包含 `is_viewed` 字段表示用户是否已查看

### 4. 获取公告详情
**GET** `/api/v1/announcements/{id}`

**请求头:**
```
Authorization: Bearer <token>
```

**响应:** 同公开接口，但包含 `is_viewed` 字段，且会记录用户查看行为

## 管理员接口（需要admin/manager权限）

### 5. 创建公告
**POST** `/api/v1/announcements`

**请求头:**
```
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体:**
```json
{
  "title": "重要通知",
  "content": "公告详细内容...",
  "summary": "公告摘要",
  "type": "urgent",
  "priority": 2,
  "publish_at": "2025-07-30T10:00:00Z",
  "expire_at": "2025-08-30T10:00:00Z",
  "is_top": true,
  "community_id": 1,
  "tags": ["通知", "重要"],
  "attachments": ["http://example.com/file.pdf"]
}
```

**字段说明:**
- `title`: 公告标题 (必填，最大200字符)
- `content`: 公告内容 (必填)
- `summary`: 公告摘要 (可选，最大500字符)
- `type`: 公告类型 (可选，normal/urgent/notice，默认normal)
- `priority`: 优先级 (可选，0普通/1重要/2紧急，默认0)
- `publish_at`: 发布时间 (可选，默认当前时间)
- `expire_at`: 过期时间 (可选)
- `is_top`: 是否置顶 (可选，默认false)
- `community_id`: 关联小区ID (可选)
- `tags`: 标签数组 (可选)
- `attachments`: 附件URL数组 (可选)

### 6. 更新公告
**PUT** `/api/v1/announcements/{id}`

**请求头:**
```
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体:** 同创建公告，所有字段都是可选的

### 7. 删除公告
**DELETE** `/api/v1/announcements/{id}`

**请求头:**
```
Authorization: Bearer <admin_token>
```

### 8. 更新公告状态
**PUT** `/api/v1/announcements/{id}/status`

**请求头:**
```
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**请求体:**
```json
{
  "status": 1
}
```

**状态值:**
- `0`: 草稿
- `1`: 已发布
- `2`: 已下线

### 9. 获取公告统计
**GET** `/api/v1/announcements/stats`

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
    "total_count": 10,
    "published_count": 8,
    "draft_count": 1,
    "top_count": 2,
    "today_views": 156
  }
}
```

## 数据字典

### 公告类型 (type)
- `normal`: 普通公告
- `urgent`: 紧急公告
- `notice`: 通知公告

### 公告状态 (status)
- `0`: 草稿
- `1`: 已发布
- `2`: 已下线

### 优先级 (priority)
- `0`: 普通
- `1`: 重要
- `2`: 紧急

## 业务规则

1. **查看权限**
   - 未认证用户只能查看置顶的已发布公告
   - 已认证用户可以查看所有已发布且未过期的公告
   - 管理员可以查看所有公告

2. **发布规则**
   - 只有admin和manager角色可以创建、编辑、删除公告
   - 公告发布后会根据publish_at时间生效
   - 过期时间到达后公告自动失效（用户端不可见）

3. **浏览统计**
   - 用户查看公告详情时会增加浏览次数
   - 同一用户同一天只计算一次浏览
   - 管理员查看不计入浏览统计

4. **小区关联**
   - 公告可以关联特定小区
   - 不关联小区的公告对所有用户可见
   - 关联小区的公告只对该小区用户可见

## 错误码

- `400`: 请求参数错误
- `401`: 未认证
- `403`: 权限不足
- `404`: 公告不存在
- `500`: 服务器内部错误

## 测试用例

### 创建公告测试
```bash
curl -X POST http://localhost:8080/api/v1/announcements \
  -H "Authorization: Bearer <admin_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试公告",
    "content": "这是一个测试公告的内容",
    "type": "normal",
    "priority": 0,
    "is_top": false,
    "tags": ["测试"]
  }'
```

### 获取公告列表测试
```bash
# 公开接口
curl http://localhost:8080/api/v1/public/announcements

# 用户接口
curl -H "Authorization: Bearer <user_token>" \
  http://localhost:8080/api/v1/announcements?page=1&page_size=10&type=urgent
```

### 管理员统计测试
```bash
curl -H "Authorization: Bearer <admin_token>" \
  http://localhost:8080/api/v1/announcements/stats
```
