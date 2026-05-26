# TodoList — Go + Gin + GORM + Vue 3

全栈待办事项应用，前后端分离架构，支持 Docker Compose 一键部署，K8s 就绪。

## 技术栈

| 层 | 技术 |
|---|---|
| 后端框架 | Gin |
| ORM | GORM (PostgreSQL) |
| 认证 | JWT (golang-jwt) |
| 前端 | Vue 3 + Vite + Pinia + Vue Router |
| HTTP 客户端 | Axios |
| 容器化 | Docker + Docker Compose |

## 项目结构

```
todolist-go/
├── cmd/server/main.go          # 入口
├── internal/
│   ├── config/                 # 配置（环境变量 + 默认值）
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
├── Dockerfile.backend          # 后端镜像构建
├── Dockerfile.frontend         # 前端镜像构建
├── nginx.conf                  # Nginx 配置（SPA + API 代理）
├── docker-compose.yml          # 一键编排
├── Makefile
└── go.mod
```

## Docker Compose 部署（推荐）

```bash
# 方式一：直接 docker compose
docker compose up -d --build

# 停止
docker compose down

# 停止并清除数据库
docker compose down -v

# 方式二：使用 dc.sh 脚本（自动探测 compose 版本，支持 proxy 配置）
./dc.sh up

# 浏览器打开 http://localhost:9099

# 停止
./dc.sh down

# 停止并清除数据库
./dc.sh down-v
```

`dc.sh` 子命令：`up` | `down` | `down-v` | `restart` | `logs [N]` | `status` | `clean` | 任意 docker compose 原生命令。

### 容器架构

```
                         宿主机                        │               Docker 内网
                                                       │
  ┌──────────┐     http://localhost:9099               │    ┌──────────────────────────────┐
  │          │─────────────────────────────────────────┼───→│  frontend (Nginx + Vue) :80  │
  │  浏览器   │                                         │    │                              │
  │          │←────────────────────────────────────────┼────│  location / {                │
  └──────────┘                                         │    │    try_files → index.html    │
                                                       │    │  }                           │
                                                       │    │  location /api/ {            │
                                                       │    │    proxy_pass backend:8088   │
                                                       │    │  }                           │
                                                       │    └──────────────┬───────────────┘
                                                       │                   │
                                                       │                   │ http://backend:8088
                                                       │                   │ Docker DNS 解析
                                                       │                   ↓
                                                       │    ┌──────────────────────────────┐
                                                       │    │  backend (Go + Gin) :8088    │
                                                       │    │  端口不暴露给宿主机            │
                                                       │    └──────────────┬───────────────┘
                                                       │                   │
                                                       │                   │ DB_HOST=db:5432
                                                       │                   ↓
                                                       │    ┌──────────────────────────────┐
                                                       │    │  db (PostgreSQL) :5432       │
                                                       │    │  volume: pgdata              │
                                                       │    └──────────────────────────────┘
```

**请求路由：**

```
请求路径                            Nginx 处理                           最终目的地
─────────────────────────────────────────────────────────────────────────────────
GET  /                              → try_files 查找文件                 静态文件: /usr/share/nginx/html/index.html
GET  /assets/index-abc.js           → try_files 查找文件                 静态文件: /usr/share/nginx/html/assets/index-abc.js
GET  /about                         → try_files 未找到文件               SPA fallback → /usr/share/nginx/html/index.html
POST /api/v1/register               → location /api/ 匹配                反向代理 → http://backend:8088/api/v1/register
GET  /api/v1/todos?status=pending   → location /api/ 匹配                反向代理 → http://backend:8088/api/v1/todos?status=pending
POST /api/v1/login                  → location /api/ 匹配                反向代理 → http://backend:8088/api/v1/login
```

关键点：
- `location /` 的 `try_files` 实现了 Vue SPA 路由 fallback——直接访问子路径 `/about` 不会 404
- `location /api/` 将 API 请求通过 Docker 内网 DNS（`backend` → 后端容器 IP）转发到 Go 服务
- 浏览器对前端和后端接口的请求都是**同源**（均指向 `localhost:9099`），不存在跨域问题
- 后端容器不对外暴露端口，只能通过前端 Nginx 代理访问

## 本地开发

```bash
# 1. 启动 PostgreSQL
make db-up

# 2. 启动后端（另一个终端）
make run

# 3. 安装前端依赖
make install-web

# 4. 启动前端开发服务器
make dev-web

# 5. 浏览器打开 http://localhost:5173
```

本地开发时，前端 Vite dev server（:5173）通过内置 proxy 将 `/api` 转发到后端（:8088）。后端连接 `localhost:5432` 的 PostgreSQL。

## 配置项

所有配置通过环境变量注入，有合理默认值：

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `SERVER_PORT` | `8088` | 后端监听端口 |
| `DB_HOST` | `localhost` | PostgreSQL 地址 |
| `DB_PORT` | `5432` | PostgreSQL 端口 |
| `DB_USER` | `todolist` | 数据库用户 |
| `DB_PASSWORD` | `todolist` | 数据库密码 |
| `DB_NAME` | `todolist` | 数据库名 |
| `DB_SSLMODE` | `disable` | SSL 模式 |
| `JWT_SECRET` | `change-me-in-production` | JWT 签名密钥（生产必改） |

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

## K8s 部署

前端和后端均为无状态服务，PostgreSQL 作为外部有状态服务单独管理：

- **Backend Deployment** — 可水平扩展到 3+ 副本，启动时自动重试连接数据库
- **Frontend Deployment** — 任意副本数，ClusterIP + Ingress 暴露
- **数据库** — 推荐使用云服务商托管 PostgreSQL 或 K8s StatefulSet
