# 公告系统功能测试指南

## 概述
本文档提供了智慧物业后端系统中公告功能的完整测试指南。公告系统实现了基于角色的权限控制，管理员可以发布和管理公告，普通用户只能查看公告。

## 权限设计

### 管理员权限（admin/manager）
- ✅ 创建公告
- ✅ 编辑公告
- ✅ 删除公告
- ✅ 修改公告状态
- ✅ 查看所有公告（包括草稿）
- ✅ 查看公告统计数据

### 普通用户权限（user）
- ✅ 查看已发布的公告
- ✅ 查看公告详情
- ✅ 记录阅读历史
- ❌ 无法创建、编辑或删除公告

## 测试环境准备

### 1. 启动服务
```bash
# 在项目根目录运行
go run cmd/server/main.go
```

### 2. 初始化数据库
确保已运行 `scripts/init.sql` 初始化数据库和测试数据。

## 自动化测试

### Linux/macOS
```bash
chmod +x test/announcement_test.sh
./test/announcement_test.sh
```

### Windows
```cmd
test\announcement_test.bat
```

## 手动测试

### 1. 管理员登录
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }'
```

保存返回的 `token` 用于后续请求。

### 2. 创建公告（管理员）
```bash
curl -X POST http://localhost:8080/api/v1/announcements \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "重要通知：系统维护",
    "content": "为了提升系统性能，我们将在本周末进行系统维护。维护期间，部分功能可能暂时不可用。感谢您的理解与配合。",
    "summary": "系统维护通知",
    "type": "urgent",
    "priority": 2,
    "is_top": true,
    "tags": ["系统维护", "重要通知"],
    "attachments": []
  }'
```

### 3. 获取公告列表（管理员视图）
```bash
curl -X GET "http://localhost:8080/api/v1/announcements?page=1&page_size=10" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

### 4. 普通用户登录
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "test_user",
    "password": "password"
  }'
```

### 5. 查看公告（普通用户）
```bash
curl -X GET "http://localhost:8080/api/v1/announcements?page=1&page_size=10" \
  -H "Authorization: Bearer YOUR_USER_TOKEN"
```

### 6. 查看公告详情（无需认证）
```bash
curl -X GET http://localhost:8080/api/v1/public/announcements/1
```

### 7. 权限测试（普通用户尝试创建公告）
```bash
curl -X POST http://localhost:8080/api/v1/announcements \
  -H "Authorization: Bearer YOUR_USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试公告",
    "content": "这应该失败"
  }'
```
预期结果：返回 403 Forbidden

## 测试用例

### 功能测试
1. **公告创建**
   - 管理员成功创建公告
   - 普通用户创建公告失败（403）

2. **公告查看**
   - 管理员可查看所有状态公告
   - 普通用户只能查看已发布公告
   - 匿名用户可查看公开公告

3. **公告编辑**
   - 管理员成功编辑公告
   - 普通用户编辑公告失败（403）

4. **公告状态管理**
   - 草稿状态：仅管理员可见
   - 发布状态：所有用户可见
   - 下线状态：仅管理员可见

5. **阅读统计**
   - 用户查看公告后自动记录阅读历史
   - 防止重复计数

### 性能测试
1. **分页查询**
   - 测试大量公告数据的分页性能
   - 验证排序和筛选效率

2. **并发访问**
   - 多用户同时访问公告列表
   - 同时查看公告详情

### 安全测试
1. **权限验证**
   - JWT token 验证
   - 角色权限检查
   - 接口防护

2. **数据验证**
   - 输入参数校验
   - XSS 防护
   - SQL 注入防护

## 预期结果

### 成功场景
- 管理员可以完整管理公告生命周期
- 普通用户可以正常浏览公告
- 阅读统计准确记录
- 搜索和筛选功能正常

### 错误场景
- 普通用户尝试管理操作返回 403
- 无效token返回 401
- 参数错误返回 400
- 资源不存在返回 404

## 故障排除

### 常见问题
1. **403 Forbidden**
   - 检查用户角色权限
   - 验证JWT token有效性

2. **404 Not Found**
   - 确认公告ID存在
   - 检查公告状态是否对当前用户可见

3. **500 Internal Server Error**
   - 检查数据库连接
   - 查看服务器日志

### 日志查看
系统日志文件位置：`logs/app.log`
```bash
tail -f logs/app.log
```

## 数据库查询

### 查看公告数据
```sql
-- 查看所有公告
SELECT id, title, type, priority, status, is_top, created_at FROM announcements;

-- 查看阅读统计
SELECT a.title, av.user_id, av.view_count, av.last_viewed 
FROM announcements a 
LEFT JOIN announcement_views av ON a.id = av.announcement_id;
```

### 清理测试数据
```sql
-- 删除测试公告
DELETE FROM announcements WHERE title LIKE '%测试%' OR title LIKE '%API测试%';

-- 清理阅读记录
DELETE FROM announcement_views WHERE announcement_id NOT IN (SELECT id FROM announcements);
```

## 注意事项

1. **测试数据**: 测试脚本会创建测试数据，测试完成后建议清理
2. **权限控制**: 确保理解不同角色的权限差异
3. **状态管理**: 注意公告状态对可见性的影响
4. **性能监控**: 关注大数据量下的查询性能
5. **安全性**: 验证所有权限控制点是否生效
