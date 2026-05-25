# 诊断：前端访问后端返回 403

## 日期

2026-05-26

## 环境

- Docker Compose 部署
- 前端：Vue 3 + nginx:1.27-alpine，容器名 `todolist-frontend`，映射端口 `9099:80`
- 后端：Go + Gin，容器名 `todolist-backend`，监听 `:8088`
- CORS 中间件：`github.com/gin-contrib/cors v1.7.7`

## 现象

浏览器访问 `http://localhost:9099`，前端页面正常加载，但所有 API 请求（如 `/api/v1/register`、`/api/v1/login`）返回 **403 Forbidden**。

## 诊断过程

### 1. 确认容器运行状态

```
docker ps -a --filter "name=todolist"
```

两个容器均正常运行，前后端容器均在 `todolist-go_default` bridge 网络上。

### 2. 确认容器间 DNS 解析

```
docker exec todolist-frontend nslookup backend
```

结果：`backend` 正确解析为 `172.18.0.2`，DNS 服务器为 Docker 内置 DNS `127.0.0.11`。DNS 无问题。

### 3. 确认容器间 HTTP 连通性

```
docker exec todolist-frontend curl -X POST http://backend:8088/api/v1/login \
  -H 'Content-Type: application/json' -d '{}'
```

结果：返回 400（参数校验错误），说明 nginx 容器到后端容器的网络连通正常。

### 4. 检查 nginx 访问日志

```
docker logs todolist-frontend --tail 30
```

关键日志：

```
POST /api/v1/register HTTP/1.1" 403 0
```

- 状态码 403
- 响应体长度 0（中间件直接拒绝，未进入业务逻辑）

### 5. 检查后端日志

```
docker logs todolist-backend --tail 30
```

关键日志：

```
[GIN] 2026/05/25 - 16:02:15 | 403 | 230.833µs | 192.168.65.1 | POST "/api/v1/register"
```

- 请求处理耗时仅 **230 微秒**，说明在中间件层被拦截，未进入业务 handler

### 6. 排查 handler 和中间件代码

- `auth_handler.go`：Register 只返回 400/409，Login 只返回 400/401，均不返回 403
- `middleware/auth.go`：AuthRequired 返回 401，不返回 403
- **CORS 中间件**：`gin-contrib/cors v1.7.7` 在 `applyCors()` 中当 origin 校验失败时调用 `c.AbortWithStatus(http.StatusForbidden)` 返回 403

### 7. 定位 CORS 中间件的判断逻辑

`config.go:71-100` 核心代码：

```go
func (cors *cors) applyCors(c *gin.Context) {
    origin := c.Request.Header.Get("Origin")    // "http://localhost:9099"
    if len(origin) == 0 {
        return  // 无 Origin header，跳过
    }
    host := c.Request.Host

    if origin == "http://"+host || origin == "https://"+host {
        return  // 同源请求，跳过 ✅
    }

    if !cors.isOriginValid(c, origin) {
        c.AbortWithStatus(http.StatusForbidden) // 403 ❌
        return
    }
    // ...
}
```

### 8. 定位 Host header 丢失端口

关键矛盾点：

| 来源 | 值 |
|---|---|
| 浏览器 `Origin` header | `http://localhost:9099` |
| 后端收到的 `c.Request.Host` | `localhost` |

同源检测：`"http://localhost:9099" == "http://" + "localhost"` → **false**

原因在于 nginx 配置：

```nginx
proxy_set_header Host $host;
```

**nginx 的 `$host` 变量不含端口号**。浏览器请求 `localhost:9099`，经过 nginx 后 `Host` header 变成 `localhost`（端口 9099 丢失）。

由于同源检测失败，CORS 中间件继续检查 `AllowOrigins` 白名单：

```go
AllowOrigins: []string{"http://localhost:5173", "http://localhost:8080"}
```

`http://localhost:9099` 不在白名单中 → **返回 403**。

### 9. 验证假设

修改 nginx 配置前，从宿主机模拟请求：

```
curl -X POST http://localhost:9099/api/v1/register \
  -H 'Content-Type: application/json' \
  -H 'Origin: http://localhost:9099' \
  -d '{"username":"test","password":"test123"}'

→ HTTP 403，响应体为空
```

## 根因

`nginx.conf` 中使用 `proxy_set_header Host $host;` —— nginx 的 `$host` 变量**不包含端口号**。浏览器请求 `localhost:9099` 时：

1. 浏览器发送 `Origin: http://localhost:9099`（含端口）
2. nginx 转发后 `Host` header 变为 `localhost`（丢失端口）
3. 后端 `c.Request.Host` = `localhost`
4. CORS 同源检测失败
5. `localhost:9099` 不在 AllowOrigins 白名单中
6. CORS 中间件返回 403

## 修复

`nginx.conf` 中将 `$host` 改为 `$http_host`（含端口的原始 Host header）：

```nginx
# 修改前
proxy_set_header Host $host;

# 修改后
proxy_set_header Host $http_host;
```

修改后重新构建部署，注册接口正常返回 201。

## 为什么开发模式不受影响

Vite 开发服务器（`vite.config.js`）配置了 proxy：

```js
proxy: {
  '/api': {
    target: 'http://localhost:8088',
    changeOrigin: true,  // ← 关键：自动将 Origin 改为 target 的 origin
  },
}
```

`changeOrigin: true` 会将 `Origin` header 改写为 `http://localhost:8088`，而后端 CORS 白名单恰好包含 `http://localhost:8080`... 实际上开发模式下 Vite proxy 修改了 Origin，使其能通过 CORS 校验。而生产 nginx 配置直接透传了浏览器的原始 Origin。

## 涉及文件

| 文件 | 角色 |
|---|---|
| `nginx.conf:17` | 修复点：`$host` → `$http_host` |
| `internal/router/router.go:18-25` | CORS 白名单配置 |
| `internal/middleware/auth.go` | Auth 中间件（排除嫌疑） |
| `web/vite.config.js` | Vite 开发 proxy（`changeOrigin: true`） |
| `web/src/api/client.js` | 前端 API 客户端（baseURL: `/api/v1`） |
