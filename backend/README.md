# Smart Property Backend

智慧物业后端系统基础架构

## 项目结构

```
Smart-property-backend/
├── cmd/                    # 应用程序入口
│   └── server/
│       └── main.go        # 主程序
├── config/                 # 配置文件
│   └── config.yaml        # 配置文件
├── internal/              # 内部代码
│   ├── config/            # 配置管理
│   ├── database/          # 数据库连接
│   ├── handlers/          # 处理器
│   ├── logger/            # 日志管理
│   ├── middleware/        # 中间件
│   ├── models/            # 数据模型
│   └── router/            # 路由管理
├── pkg/                   # 公共包
│   ├── response/          # 响应处理
│   └── utils/             # 工具函数
├── logs/                  # 日志文件目录
├── go.mod                 # Go模块文件
└── README.md              # 项目说明
```

## 技术栈

- **框架**: Gin (HTTP web框架)
- **配置管理**: Viper
- **日志处理**: Zap + Lumberjack (日志轮转)
- **数据库**: GORM + MySQL
- **追踪**: UUID (请求追踪)

## 功能特性

### 基础架构
- ✅ Gin框架路由管理
- ✅ Viper配置文件管理
- ✅ Zap结构化日志
- ✅ GORM数据库ORM
- ✅ MySQL数据库连接

### 中间件
- ✅ 请求追踪中间件 (Trace ID, Request ID)
- ✅ 日志记录中间件
- ✅ 错误恢复中间件
- ✅ 跨域处理中间件
- ✅ 错误处理中间件
- ✅ JWT认证中间件
- ✅ 权限控制中间件

### 认证与权限
- ✅ 用户注册与登录
- ✅ JWT Token认证
- ✅ 密码加密 (bcrypt)
- ✅ 角色权限控制 (admin/manager/user)
- ✅ 用户信息管理
- ✅ 密码修改功能

### 其他特性
- ✅ 统一响应格式
- ✅ 优雅关闭
- ✅ 健康检查接口
- ✅ 配置热加载支持
- ✅ 日志轮转

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库

修改 `config/config.yaml` 中的数据库配置:

```yaml
database:
  host: "localhost"
  port: 3306
  username: "root"
  password: "your_password"
  dbname: "smart_property"
```

### 3. 创建数据库

```sql
CREATE DATABASE smart_property CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. 运行应用

```bash
go run cmd/server/main.go
```

### 5. 测试接口

```bash
# 健康检查
curl http://localhost:8080/health

# Ping测试
curl http://localhost:8080/ping

# 用户注册
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "real_name": "测试用户"
  }'

# 用户登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }'

# 获取用户信息（需要token）
curl -X GET http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"

# 系统信息
curl http://localhost:8080/api/v1/example/info

# 测试接口
curl http://localhost:8080/api/v1/example/test
```

### 6. 使用测试脚本

```bash
# Linux/macOS
chmod +x test/api_test.sh
./test/api_test.sh

# Windows
test\api_test.bat
```

## API接口

### 系统接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/ping` | 简单ping测试 |

### 认证接口

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| POST | `/api/v1/auth/register` | 用户注册 | 公开 |
| POST | `/api/v1/auth/login` | 用户登录 | 公开 |
| GET | `/api/v1/auth/profile` | 获取当前用户信息 | 认证 |
| PUT | `/api/v1/auth/profile` | 更新用户信息 | 认证 |
| POST | `/api/v1/auth/change-password` | 修改密码 | 认证 |
| POST | `/api/v1/auth/logout` | 用户登出 | 认证 |

### 用户管理接口

| 方法 | 路径 | 描述 | 权限 |
|------|------|------|------|
| GET | `/api/v1/users` | 获取用户列表 | 管理员 |
| GET | `/api/v1/users/:id` | 获取用户信息 | 管理员 |
| PUT | `/api/v1/users/:id/status` | 更新用户状态 | 管理员 |

### 示例接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/example/info` | 获取系统信息 |
| GET | `/api/v1/example/test` | 测试接口 |

## 配置说明

### 应用配置
- `app.name`: 应用名称
- `app.version`: 应用版本
- `app.mode`: 运行模式 (development/production)
- `app.port`: 监听端口

### 数据库配置
- `database.host`: 数据库主机
- `database.port`: 数据库端口
- `database.username`: 用户名
- `database.password`: 密码
- `database.dbname`: 数据库名称

### 日志配置
- `log.level`: 日志级别 (debug/info/warn/error)
- `log.format`: 日志格式 (json/console)
- `log.output`: 日志输出文件
- `log.max_size`: 日志文件最大大小(MB)

## 中间件说明

### 请求追踪 (RequestTracing)
- 为每个请求生成唯一的 Trace ID 和 Request ID
- 支持从请求头获取现有的追踪ID
- 将追踪信息添加到响应头

### 日志记录 (ZapLogger)
- 记录所有HTTP请求的详细信息
- 包含请求方法、路径、状态码、延迟等
- 根据状态码自动调整日志级别

### 错误处理 (Recovery & ErrorHandler)
- 捕获panic并记录详细错误信息
- 统一错误响应格式
- 包含堆栈跟踪信息

### 跨域处理 (CORS)
- 支持配置化的CORS策略
- 处理预检请求
- 支持凭证传递

## 响应格式

所有API响应都遵循统一格式：

```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "trace_id": "uuid",
  "request_id": "uuid"
}
```

## 开发说明

### 添加新的路由

1. 在 `internal/handlers/` 下创建处理器
2. 在 `internal/router/router.go` 中注册路由
3. 可选：添加相应的中间件

### 添加新的中间件

1. 在 `internal/middleware/` 下创建中间件文件
2. 在 `internal/router/router.go` 中注册中间件

### 数据库模型

1. 在 `internal/models/` 下定义模型
2. 继承 `BaseModel` 获得基础字段
3. 使用GORM标签定义约束

## 部署建议

### 生产环境配置

1. 设置 `app.mode` 为 `production`
2. 配置合适的日志级别 (`info` 或 `warn`)
3. 设置数据库连接池参数
4. 配置反向代理 (Nginx)

### Docker部署

可以创建Dockerfile进行容器化部署:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o smart-property cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/smart-property .
COPY --from=builder /app/config ./config
CMD ["./smart-property"]
```

## 许可证

MIT License
