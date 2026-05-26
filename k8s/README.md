# K8s 部署手册

## 架构总览

```
NodePort :30080 → frontend-service → [frontend × 2] → backend-service → [backend × 3] → postgres-service → [postgres × 1 + PVC]
```

| 组件 | 副本数 | Service 类型 | 说明 |
|---|---|---|---|
| frontend | 2 | NodePort (:30080) | Nginx + Vue 静态文件 |
| backend | 3 | ClusterIP | Go + Gin API |
| postgres | 1 | ClusterIP | PostgreSQL 17，10Gi PVC |

## 前置条件

- K8s 集群已就绪（`kubectl cluster-info`）
- 集群节点能拉取镜像（本地构建需配合 `docker save`/`ctr image import` 或私有仓库）
- `kubectl` 已配置正确的 context

## 第一步：构建镜像

```bash
cd /Users/thr/Documents/Claude/Projects/todolist-go

# 构建后端镜像
docker build -t todolist-backend:latest -f Dockerfile.backend .

# 构建前端镜像
docker build -t todolist-frontend:latest -f Dockerfile.frontend .
```

---

### 镜像分发

根据集群环境选择其中一种方式：

**方式 A：单节点集群（minikube / kind / Docker Desktop K8s）**

```bash
# minikube
eval $(minikube docker-env)
docker build -t todolist-backend:latest -f Dockerfile.backend .
docker build -t todolist-frontend:latest -f Dockerfile.frontend .

# kind
kind load docker-image todolist-backend:latest
kind load docker-image todolist-frontend:latest
```

**方式 B：多节点集群 — 导出导入**

```bash
# 在构建机器上导出
docker save todolist-backend:latest -o todolist-backend.tar
docker save todolist-frontend:latest -o todolist-frontend.tar

# 拷贝到每个节点并导入
scp todolist-backend.tar todolist-frontend.tar node1:/tmp/
ssh node1 "docker load -i /tmp/todolist-backend.tar && docker load -i /tmp/todolist-frontend.tar"
# 适用于 containerd 运行时:
# ssh node1 "ctr -n k8s.io images import /tmp/todolist-backend.tar"
# ssh node1 "ctr -n k8s.io images import /tmp/todolist-frontend.tar"
```

**方式 C：推送到私有镜像仓库**

```bash
docker tag todolist-backend:latest registry.example.com/todolist/backend:latest
docker tag todolist-frontend:latest registry.example.com/todolist/frontend:latest
docker push registry.example.com/todolist/backend:latest
docker push registry.example.com/todolist/frontend:latest

# 然后修改 k8s/06-backend-deployment.yaml 和 k8s/09-frontend-deployment.yaml 中的 image 字段
```

---

## 第二步：部署到集群

```bash
cd /Users/thr/Documents/Claude/Projects/todolist-go

# 一次性部署所有资源（按文件名顺序）
kubectl apply -f k8s/

# 或者分步部署
kubectl apply -f k8s/00-namespace.yaml
kubectl apply -f k8s/01-postgres-pvc.yaml
kubectl apply -f k8s/02-postgres-deployment.yaml
kubectl apply -f k8s/03-postgres-service.yaml
kubectl apply -f k8s/04-backend-configmap.yaml
kubectl apply -f k8s/05-backend-secret.yaml
kubectl apply -f k8s/06-backend-deployment.yaml
kubectl apply -f k8s/07-backend-service.yaml
kubectl apply -f k8s/08-frontend-configmap.yaml
kubectl apply -f k8s/09-frontend-deployment.yaml
kubectl apply -f k8s/10-frontend-service.yaml
```

## 第三步：验证部署

```bash
# 查看所有资源状态
kubectl -n todolist get all

# 观察 Pod 启动过程
kubectl -n todolist get pods -w

# 期望输出：
# NAME                        READY   STATUS    RESTARTS   AGE
# postgres-xxxxxxxxxx-xxxxx   1/1     Running   0          30s
# backend-xxxxxxxxxx-xxxxx    1/1     Running   0          30s
# backend-xxxxxxxxxx-xxxxx    1/1     Running   0          30s
# backend-xxxxxxxxxx-xxxxx    1/1     Running   0          30s
# frontend-xxxxxxxxxx-xxxxx   1/1     Running   0          30s
# frontend-xxxxxxxxxx-xxxxx   1/1     Running   0          30s
```

```bash
# 检查 Pod 日志
kubectl -n todolist logs deployment/backend
kubectl -n todolist logs deployment/frontend
kubectl -n todolist logs deployment/postgres

# 检查 Service
kubectl -n todolist get svc
# 期望输出：
# NAME                TYPE        CLUSTER-IP      PORT(S)        AGE
# postgres-service    ClusterIP   10.x.x.x        5432/TCP       1m
# backend-service     ClusterIP   10.x.x.x        8088/TCP       1m
# frontend-service    NodePort    10.x.x.x        80:30080/TCP   1m
```

## 第四步：访问应用

```bash
# 获取任意节点 IP
kubectl get nodes -o wide

# 浏览器打开: http://<任意节点IP>:30080

# 如果是 minikube:
minikube service -n todolist frontend-service

# 如果集群在本地无法直接访问，使用端口转发:
kubectl -n todolist port-forward service/frontend-service 9099:80
# 浏览器打开 http://localhost:9099
```

## 常用运维操作

```bash
# 查看日志（实时）
kubectl -n todolist logs -f deployment/backend
kubectl -n todolist logs -f deployment/frontend

# 进入容器调试
kubectl -n todolist exec -it deployment/backend -- sh
kubectl -n todolist exec -it deployment/postgres -- psql -U todolist

# 扩容
kubectl -n todolist scale deployment/backend --replicas=5
kubectl -n todolist scale deployment/frontend --replicas=4

# 滚动重启
kubectl -n todolist rollout restart deployment/backend
kubectl -n todolist rollout restart deployment/frontend

# 查看滚动更新状态
kubectl -n todolist rollout status deployment/backend

# 回滚
kubectl -n todolist rollout undo deployment/backend

# 删除整个应用
kubectl delete namespace todolist
```

## 配置修改

### 修改 Nginx 配置

```bash
# 编辑 ConfigMap
kubectl -n todolist edit configmap frontend-nginx-config

# 重启前端使配置生效
kubectl -n todolist rollout restart deployment/frontend
```

### 修改后端环境变量

```bash
# 非敏感配置
kubectl -n todolist edit configmap backend-config

# 敏感配置（密码、JWT 密钥）
kubectl -n todolist edit secret backend-secret

# 重启后端使配置生效
kubectl -n todolist rollout restart deployment/backend
```

### 更新镜像

```bash
# 构建新镜像 → 分发 → 更新 Deployment
kubectl -n todolist set image deployment/backend backend=todolist-backend:v2
kubectl -n todolist set image deployment/frontend frontend=todolist-frontend:v2
```

## 文件顺序说明

文件名以数字前缀排序，确保 `kubectl apply -f k8s/` 按正确依赖顺序执行：

```
00  Namespace          — 先创建命名空间
01  PVC                — 持久卷声明（供 postgres 使用）
02  PostgreSQL Dep     — 数据库先启动
03  PostgreSQL Svc     — 数据库 DNS 就绪
04  Backend ConfigMap  — 后端配置
05  Backend Secret     — 后端敏感信息
06  Backend Dep        — 后端启动（重试连接 DB）
07  Backend Svc        — 后端 DNS 就绪
08  Frontend ConfigMap — Nginx 配置
09  Frontend Dep       — 前端启动
10  Frontend Svc       — 前端对外暴露
```

> `kubectl apply -f <dir>` 按文件名字典序执行，数字前缀保证了 Namespace → PVC → PostgreSQL → Backend → Frontend 的顺序。
