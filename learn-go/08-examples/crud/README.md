# Go CRUD 案例

这是一个使用 Go 语言构建的完整 CRUD（创建、读取、更新、删除）应用程序示例，用于管理用户信息。

## 功能特性

- ✅ 用户创建 (Create)
- ✅ 用户查询 (Read) - 单个用户和所有用户
- ✅ 用户更新 (Update)
- ✅ 用户删除 (Delete)
- ✅ SQLite 数据库存储
- ✅ RESTful API 设计
- ✅ JSON 数据格式
- ✅ 错误处理
- ✅ 优雅关闭

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Gorilla Mux
- **数据库**: SQLite3
- **数据格式**: JSON

## 项目结构

```
hello-go/
├── main.go          # 主程序入口
├── models.go        # 数据模型定义
├── database.go      # 数据库连接和初始化
├── crud.go          # CRUD 操作函数
├── handlers.go      # HTTP 处理器和路由
├── go.mod           # Go 模块依赖
└── README.md        # 项目文档
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 运行程序

```bash
go run .
```

服务器将在 `http://localhost:8080` 启动。

### 3. 测试 API

#### 健康检查
```bash
curl http://localhost:8080/health
```

#### 创建用户
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "age": 25
  }'
```

#### 获取所有用户
```bash
curl http://localhost:8080/api/v1/users
```

#### 获取单个用户
```bash
curl http://localhost:8080/api/v1/users/1
```

#### 更新用户
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三丰",
    "age": 30
  }'
```

#### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

## API 端点

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/api/v1/users` | 创建用户 |
| GET | `/api/v1/users` | 获取所有用户 |
| GET | `/api/v1/users/{id}` | 获取单个用户 |
| PUT | `/api/v1/users/{id}` | 更新用户 |
| DELETE | `/api/v1/users/{id}` | 删除用户 |

## 数据模型

### User 用户模型
```json
{
  "id": 1,
  "name": "张三",
  "email": "zhangsan@example.com",
  "age": 25,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 创建用户请求
```json
{
  "name": "张三",
  "email": "zhangsan@example.com",
  "age": 25
}
```

### 更新用户请求
```json
{
  "name": "张三丰",
  "email": "zhangsanfeng@example.com",
  "age": 30
}
```

## 响应格式

### 成功响应
```json
{
  "success": true,
  "message": "操作成功",
  "data": { ... }
}
```

### 错误响应
```json
{
  "success": false,
  "message": "错误信息"
}
```

## 数据库

项目使用 SQLite 数据库，数据库文件 `users.db` 会在首次运行时自动创建。

### 用户表结构
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    age INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## 开发说明

1. **模块化设计**: 代码按功能分离到不同文件，便于维护
2. **错误处理**: 完善的错误处理和用户友好的错误信息
3. **数据验证**: 基本的输入数据验证
4. **优雅关闭**: 支持信号处理，优雅关闭服务器
5. **RESTful API**: 遵循 REST 设计原则

## 扩展建议

- 添加用户认证和授权
- 实现数据分页
- 添加数据验证中间件
- 集成日志系统
- 添加单元测试
- 支持环境配置
- 添加数据库迁移
- 实现软删除功能

## 许可证

MIT License
