# 部署问题总结

## 一、Docker 部署阶段

### 1. 端口冲突

**现象：** 启动后端报 `bind: address already in use :8080`

**原因：** Docker 容器 `gva-web` 占用了 8080 端口。

**解决：** 改监听端口为 8088（`config.go` 默认值即为 8088）。

---

### 2. CGO_ENABLED=0 导致 SQLite 驱动无法工作

**现象：** 后端容器启动后反复报错：
```
Binary was compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo to work. This is a stub
```

**原因：** `mattn/go-sqlite3` 驱动底层是 C 库，`CGO_ENABLED=0` 禁用了 CGO 导致编译产物是 stub，运行时报错。

**解决：**
- 在 builder 阶段安装 `gcc musl-dev`，移除 `CGO_ENABLED=0`
- 后续迁移到 PostgreSQL 后，`pgx` 驱动是纯 Go，恢复 `CGO_ENABLED=0` 编译

**文件：** `Dockerfile.backend`

---

### 3. nginx proxy_set_header Host 的坑

**现象：** 无直接报错，但潜在隐患。

**原因：** 原配置使用 `$http_host`（客户端原始 Host 头含端口号），如 `localhost:9099`，后端收到的 Host 不一致。

**解决：** 改用 `$host`（Nginx 规范化的 hostname，不含端口），且统一加 `proxy_set_header Origin ""` 清除 Origin 头避免 CORS 误判。

**文件：** `nginx.conf`、`k8s/08-frontend-configmap.yaml`

---

### 4. SQLite 不支持多副本 —— 迁移 PostgreSQL

**现象：** K8s 部署需要 3 副本，但 SQLite 是文件数据库，ReadWriteOnce PVC 只能挂给一个 Pod。

**解决：** 数据库从 SQLite 迁移到 PostgreSQL：

| 层 | 改动 |
|---|---|
| `go.mod` | `gorm.io/driver/sqlite` → `gorm.io/driver/postgres` |
| `config.go` | `DBPath` → `DBHost/DBPort/DBUser/DBPassword/DBName/DBSSLMode` |
| `database.go` | SQLite 文件连接 → PostgreSQL DSN + 30 次重试 |
| `docker-compose.yml` | 新增 `db` 服务（PostgreSQL 17 + healthcheck） |
| `Dockerfile.backend` | 移除 `gcc musl-dev`，恢复 `CGO_ENABLED=0`（pgx 纯 Go 驱动） |

---

## 二、K8s 部署阶段

### 5. kubectl 需要 sudo

**现象：** `kubectl get nodes` 报 `permission denied`，K3s 的 kubeconfig 属主是 root。

**解决：** 所有 kubectl 命令加 `sudo`，格式为：
```bash
multipass exec k3sMaster -- sudo kubectl ...
```

---

### 6. K8s 节点名与 Multipass 实例名不一致

**现象：** K8s 节点名是 `k3smaster`（全小写），Multipass 实例名是 `k3sMaster`（大写 M）。从 kubectl 获取的节点名无法用于 `multipass transfer`。

**解决：** NODES 变量直接用 Multipass 实例名，不依赖 kubectl 输出：
```bash
NODES=(k3sMaster k3sNode1 k3sNode2)
```

**文件：** `k8s/MULTIPASS.md`

---

### 7. zsh 数组与字符串分割

**现象：** `NODES="k3sMaster k3sNode1 k3sNode2"` 在 zsh 中不按空格分割，for 循环只迭代一次，把所有节点当作一个名字。

**原因：** zsh 不像 bash 那样自动对未加引号的变量做 word splitting。

**解决：** 使用数组语法，bash 和 zsh 都兼容：
```bash
NODES=(k3sMaster k3sNode1 k3sNode2)
for node in $NODES; do ...
```

**文件：** `k8s/MULTIPASS.md`

---

### 8. 多个 YAML 文件不能直接 cat

**现象：** `cat k8s/*.yaml | kubectl apply -f -` 报错：
```
strict decoding error: unknown field "data", unknown field "stringData", unknown field "type"
```

**原因：** kubectl 按 YAML 文档流解析 stdin，多个文件直接拼接缺少 `---` 分隔符，kubectl 把前一个文件的字段误读到后一个文件中。

**解决：** 每个文件前加 `---`：
```bash
(for f in k8s/*.yaml; do echo "---"; cat "$f"; done) | kubectl apply -f -
```

**文件：** `k8s/MULTIPASS.md`

---

### 9. NodePort 已被占用

**现象：** `frontend-service` 创建时报 `nodePort: Invalid value: 30080: provided port is already allocated`

**解决：** 换用 `30090`。

**文件：** `k8s/10-frontend-service.yaml`

---

### 10. 健康检查导致 CrashLoopBackOff

**现象：** 后端 Pod 反复重启，`kubectl logs` 显示 `GET /api/v1/login | 404`，最终进入 `CrashLoopBackOff`。

**原因：** livenessProbe 和 readinessProbe 配置为：
```yaml
httpGet:
  path: /api/v1/login
  port: 8088
```
但 `/api/v1/login` 只接受 POST，GET 请求返回 404。HTTP 探针对 2xx 和 3xx 以外的状态码视为失败，K8s 判定 Pod 不健康并重启。

**解决：** 改为 TCP 探针，仅检查端口连通性：
```yaml
tcpSocket:
  port: 8088
```

**文件：** `k8s/06-backend-deployment.yaml`

---

### 11. CORS 导致浏览器请求 403

**现象：** curl 测试注册接口返回 201，但浏览器注册返回 403。后端日志：
```
[GIN] POST "/api/v1/register" | 403
```

**原因：** 后端 CORS 中间件将 `Origin: http://192.168.2.5:30090` 与白名单 `["http://localhost:5173", "http://localhost:8080"]` 比较，不匹配，返回 403。

curl 不发送 `Origin` 头，所以不受影响；浏览器同源请求也会携带 `Origin`，触发 CORS 拦截。

**解决：** Nginx 代理到后端时清除 Origin：
```nginx
proxy_set_header Origin "";
```

Docker 和 K8s 环境前后端均同源（都通过 Nginx 访问），不需要 CORS。

**文件：** `nginx.conf`、`k8s/08-frontend-configmap.yaml`

---

## 三、应用层问题

### 12. 注册接口 TOCTOU 竞态条件

**位置：** `internal/service/auth_service.go`

**现象：** 快速双击注册按钮可能导致第二请求越过唯一约束检查，直接撞数据库返回 `UNIQUE constraint failed`。

**原因：** 用户名重复检查（SELECT）和插入（INSERT）是两个独立操作，没有包裹在事务中。并发时两个请求同时通过 SELECT 检查，第一个 INSERT 成功后第二个撞唯一约束。

**修复方案：** 将检查和插入放入数据库事务。

---

## 四、开发环境问题

### 13. GoLand 中 .vue 文件无语法高亮

**原因：** GoLand 是 Go 专长 IDE，即使安装了 Vue.js 插件，File Types 中可能没有注册 Vue 类型。

**解决：**
- Preferences → Editor → File Types → `+` 创建新类型
- Name: `Vue Single File Component`
- Patterns: `*.vue`
- 关联 HTML 语法高亮

---

## 关键决策记录

| 决策 | 原因 |
|---|---|
| SQLite → PostgreSQL | K8s 多副本需要共享数据库 |
| CGO_ENABLED=0 | pgx 是纯 Go 驱动，静态编译更小更快 |
| 健康检查 httpGet → tcpSocket | login 端点只接受 POST，不适合 GET 探针 |
| Nginx 清除 Origin 头 | 生产环境 Nginx 代理后同源，CORS 不适用 |
| NodePort 30080 → 30090 | 30080 已被其他服务占用 |
