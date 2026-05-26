# TodoList — Go + Gin + GORM + Vue 3

> SQLite 版本，使用本地文件数据库，零依赖开箱即用。

全栈待办事项应用，前后端分离架构。

## 技术栈

| 层 | 技术 |
|---|---|
| 后端框架 | Gin |
| ORM | GORM (SQLite) |
| 认证 | JWT (golang-jwt) |
| 前端 | Vue 3 + Vite + Pinia + Vue Router |
| HTTP 客户端 | Axios |

## 项目结构

```
todolist-go/
├── cmd/server/main.go          # 入口
├── internal/
│   ├── config/                 # 配置
│   ├── database/               # GORM 初始化 & 自动迁移
│   ├── model/                  # 数据模型 (User, Todo, Category)
│   ├── repository/             # 数据访问层
│   ├── service/                # 业务逻辑层
│   ├── handler/                # HTTP 处理层
│   ├── middleware/             # JWT 鉴权 & 日志
│   ├── router/                 # 路由注册
│   └── dto/                    # 请求/响应结构体
├── web/                        # Vue 3 前端
│   └── src/
│       ├── api/                # Axios 封装
│       ├── stores/             # Pinia 状态
│       ├── router/             # Vue Router
│       └── views/              # 页面组件
├── Makefile
└── go.mod
```

## 快速开始

```bash
# 1. 安装 Go 依赖并启动后端
go mod tidy
make run

# 2. 另一个终端，安装前端依赖并启动
make install-web
make dev-web

# 3. 浏览器打开 http://localhost:5173
```

后端默认监听 `:8080`，前端 Vite 开发服务器在 `:5173`，API 请求通过 Vite proxy 转发到后端。

## API 端点

### 公开

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | /api/v1/register | 注册 |
| POST | /api/v1/login | 登录，返回 JWT token |

### 需认证 (Header: `Authorization: Bearer <token>`)

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | /api/v1/todos | 创建待办 |
| GET | /api/v1/todos | 列表（支持筛选/分页/排序） |
| GET | /api/v1/todos/:id | 详情 |
| PUT | /api/v1/todos/:id | 更新 |
| DELETE | /api/v1/todos/:id | 删除 |
| POST | /api/v1/categories | 创建分类 |
| GET | /api/v1/categories | 列表 |
| PUT | /api/v1/categories/:id | 更新 |
| DELETE | /api/v1/categories/:id | 删除 |

### Todo 列表查询参数

| 参数 | 说明 | 示例 |
|---|---|---|
| status | 状态筛选 | pending / in_progress / completed |
| priority | 优先级筛选 | low / medium / high |
| category_id | 分类筛选 | 1 |
| search | 标题/描述搜索 | 买牛奶 |
| sort_by | 排序字段 | created_at / priority / due_date / title |
| sort_order | 排序方向 | asc / desc |
| page | 页码 | 1 |
| page_size | 每页条数 | 20 (最大 100) |
