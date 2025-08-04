# 聊天功能测试指南

## 概述
本文档提供智慧物业后端系统聊天功能的完整测试指南。聊天功能实现了基于角色的权限控制：
- **管理员（物业人员）**：可以创建群聊、邀请用户、管理群成员
- **普通用户**：只能被邀请加入群聊，在群内发送消息和查看历史记录

## 功能架构

### 权限设计
```
管理员权限（admin/manager）:
├── 创建群聊 ✅
├── 邀请用户加入群聊 ✅
├── 查看所有群聊 ✅
├── 发送消息 ✅
├── 查看消息历史 ✅
└── 管理群成员（禁言等）✅

普通用户权限（user）:
├── 创建群聊 ❌
├── 邀请用户 ❌
├── 接受/拒绝邀请 ✅
├── 查看已加入的群聊 ✅
├── 发送消息 ✅
└── 查看消息历史 ✅
```

### 数据模型关系
```
Users (用户表)
├── ChatGroups (群聊表) - 创建者关系
├── ChatGroupMembers (群成员表) - 成员关系
├── ChatMessages (消息表) - 发送者关系
├── ChatInvitations (邀请表) - 邀请者/被邀请者关系
└── ChatMessageReads (消息已读表) - 阅读者关系
```

## 测试环境准备

### 1. 数据库初始化
确保运行了完整的数据库初始化脚本：
```bash
mysql -u root -p smart_property < scripts/init.sql
```

### 2. 启动服务
```bash
cd "c:\Users\v-allenyu\Codes\smart backend\Smart-property-backend"
go run cmd/server/main.go
```

### 3. 验证服务状态
```bash
curl http://localhost:8080/health
```

## 自动化测试

### 运行完整测试套件

**Linux/macOS:**
```bash
chmod +x test/chat_test.sh
./test/chat_test.sh
```

**Windows:**
```cmd
test\chat_test.bat
```

### 测试覆盖范围
自动化测试脚本包含以下测试场景：

1. **认证测试**
   - 管理员登录
   - 普通用户登录
   - Token获取验证

2. **群聊管理测试**
   - 管理员创建群聊
   - 获取群聊列表
   - 查看群聊详情
   - 搜索和筛选功能

3. **邀请管理测试**
   - 管理员邀请用户
   - 查看邀请列表
   - 接受/拒绝邀请

4. **消息功能测试**
   - 发送文本消息
   - 获取消息列表
   - 标记消息已读

5. **权限控制测试**
   - 普通用户尝试创建群聊（应失败）
   - 非群成员访问群消息（应失败）

6. **统计功能测试**
   - 聊天统计数据

## 手动测试

### 步骤1: 获取认证Token

**管理员登录:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }'
```

**普通用户登录:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "test_user",
    "password": "password"
  }'
```

保存返回的 `token` 用于后续请求。

### 步骤2: 群聊管理测试

**创建群聊（管理员权限）:**
```bash
curl -X POST http://localhost:8080/api/v1/groups \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "业主服务群",
    "description": "为业主提供便民服务和问题解答",
    "type": "official",
    "max_members": 300,
    "community_id": 1,
    "is_public": true
  }'
```

**获取群聊列表:**
```bash
curl -X GET "http://localhost:8080/api/v1/groups?page=1&page_size=10" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**搜索群聊:**
```bash
curl -X GET "http://localhost:8080/api/v1/groups?keyword=服务&type=official" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 步骤3: 邀请管理测试

**邀请用户加入群聊:**
```bash
curl -X POST http://localhost:8080/api/v1/groups/1/invite \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_ids": [3],
    "message": "欢迎加入业主服务群，我们将为您提供优质的物业服务"
  }'
```

**查看邀请列表:**
```bash
curl -X GET "http://localhost:8080/api/v1/invitations?status=pending" \
  -H "Authorization: Bearer YOUR_USER_TOKEN"
```

**接受邀请:**
```bash
curl -X POST http://localhost:8080/api/v1/invitations/1/respond \
  -H "Authorization: Bearer YOUR_USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"action": "accept"}'
```

### 步骤4: 消息功能测试

**发送消息:**
```bash
curl -X POST http://localhost:8080/api/v1/groups/1/messages \
  -H "Authorization: Bearer YOUR_USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content": "大家好！很高兴加入这个群聊，有什么问题可以随时交流。",
    "message_type": "text"
  }'
```

**发送回复消息:**
```bash
curl -X POST http://localhost:8080/api/v1/groups/1/messages \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content": "欢迎新成员！",
    "message_type": "text",
    "reply_to_id": 1
  }'
```

**获取消息列表:**
```bash
curl -X GET "http://localhost:8080/api/v1/groups/1/messages?page=1&page_size=20" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**标记消息已读:**
```bash
curl -X POST http://localhost:8080/api/v1/messages/1/read \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 步骤5: 统计功能测试

**获取聊天统计:**
```bash
curl -X GET http://localhost:8080/api/v1/groups/stats \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 功能测试用例

### 测试用例1: 群聊创建流程
```
前置条件: 管理员已登录
测试步骤:
1. 使用管理员token创建群聊
2. 验证群聊创建成功
3. 验证创建者自动成为群管理员
4. 验证系统消息自动生成

预期结果:
- 返回201状态码
- 群聊信息完整
- 创建者角色为admin
- 成员列表包含创建者
```

### 测试用例2: 邀请流程测试
```
前置条件: 群聊已创建，有管理员和普通用户
测试步骤:
1. 管理员发送邀请
2. 用户查看邀请列表
3. 用户接受邀请
4. 验证用户成功加入群聊
5. 验证系统消息生成

预期结果:
- 邀请记录创建成功
- 用户可以查看待处理邀请
- 接受后成为群成员
- 生成加入系统消息
```

### 测试用例3: 消息发送与阅读
```
前置条件: 用户已加入群聊
测试步骤:
1. 发送文本消息
2. 其他用户查看消息列表
3. 标记消息为已读
4. 验证已读状态更新

预期结果:
- 消息发送成功
- 消息在列表中显示
- 已读状态正确更新
- 消息统计准确
```

### 测试用例4: 权限控制测试
```
测试场景:
1. 普通用户尝试创建群聊 → 403错误
2. 非群成员尝试发送消息 → 401错误
3. 非群成员尝试查看消息 → 401错误
4. 普通用户尝试邀请他人 → 403错误

预期结果: 所有权限限制正确生效
```

## 性能测试

### 并发测试
```bash
# 使用Apache Bench测试并发性能
ab -n 100 -c 10 -H "Authorization: Bearer TOKEN" \
   http://localhost:8080/api/v1/groups

# 测试消息发送性能
ab -n 50 -c 5 -p message.json -T application/json \
   -H "Authorization: Bearer TOKEN" \
   http://localhost:8080/api/v1/groups/1/messages
```

### 大数据量测试
```sql
-- 插入大量测试消息
INSERT INTO chat_messages (group_id, sender_id, content, message_type, status, created_at, updated_at)
SELECT 1, 1, CONCAT('测试消息 ', seq), 'text', 1, NOW(), NOW()
FROM (
  SELECT (@row_number:=@row_number + 1) AS seq
  FROM information_schema.columns c1, information_schema.columns c2, (SELECT @row_number:=0) r
  LIMIT 1000
) t;
```

## 错误处理测试

### 常见错误场景
1. **无效Token**: 401 Unauthorized
2. **权限不足**: 403 Forbidden  
3. **资源不存在**: 404 Not Found
4. **参数错误**: 400 Bad Request
5. **服务器错误**: 500 Internal Server Error

### 测试验证
```bash
# 测试无效token
curl -X POST http://localhost:8080/api/v1/groups \
  -H "Authorization: Bearer INVALID_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "test"}'

# 测试权限不足
curl -X POST http://localhost:8080/api/v1/groups \
  -H "Authorization: Bearer USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "test"}'
```

## 数据验证

### 检查数据完整性
```sql
-- 验证群聊数据
SELECT g.*, u.username as creator_name, 
       COUNT(m.id) as member_count
FROM chat_groups g
LEFT JOIN users u ON g.creator_id = u.id
LEFT JOIN chat_group_members m ON g.id = m.group_id AND m.status = 1
GROUP BY g.id;

-- 验证消息数据
SELECT g.name as group_name, m.content, u.username as sender_name, m.created_at
FROM chat_messages m
JOIN chat_groups g ON m.group_id = g.id
JOIN users u ON m.sender_id = u.id
ORDER BY m.created_at DESC
LIMIT 10;

-- 验证邀请数据
SELECT i.*, g.name as group_name, 
       u1.username as inviter_name, 
       u2.username as invitee_name
FROM chat_invitations i
JOIN chat_groups g ON i.group_id = g.id
JOIN users u1 ON i.inviter_id = u1.id
JOIN users u2 ON i.invitee_id = u2.id;
```

## 故障排除

### 常见问题解决

**1. 群聊创建失败**
- 检查用户权限（是否为admin/manager）
- 验证请求参数格式
- 检查群聊名称是否重复

**2. 邀请功能异常**
- 确认邀请者是群管理员
- 检查被邀请用户是否存在
- 验证群成员数量限制

**3. 消息发送失败**
- 确认用户是群成员
- 检查是否被禁言
- 验证消息内容格式

**4. 权限验证失败**
- 检查JWT token有效性
- 验证用户角色设置
- 确认中间件配置正确

### 日志查看
```bash
# 查看应用日志
tail -f logs/app.log

# 查看错误日志
grep ERROR logs/app.log

# 查看特定功能日志
grep "chat\|group\|message" logs/app.log
```

## 测试报告模板

### 测试结果记录
```
测试时间: 2025-07-30
测试环境: 开发环境
测试人员: [姓名]

功能测试结果:
✅ 群聊创建功能
✅ 邀请管理功能  
✅ 消息发送功能
✅ 权限控制功能
✅ 统计功能

性能测试结果:
- 并发用户数: 10
- 响应时间: < 200ms
- 错误率: 0%

发现问题:
[记录发现的问题]

改进建议:
[记录改进建议]
```

## 注意事项

1. **数据清理**: 测试完成后清理测试数据
2. **环境隔离**: 使用独立的测试数据库
3. **权限验证**: 重点测试权限边界场景
4. **性能监控**: 关注大数据量下的性能表现
5. **日志记录**: 保留详细的测试日志用于问题排查
