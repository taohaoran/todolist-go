# Multipass 三节点部署手册

## 集群信息确认

K3s 默认使用 containerd 作为容器运行时，导入镜像命令为 `ctr -n k8s.io images import`。

```bash
# 节点列表（确认 3 台虚拟机都已加入）
multipass exec k3sMaster -- sudo kubectl get nodes -o wide
```



## 第一步：构建镜像

```bash
cd /Users/thr/Documents/Claude/Projects/todolist-go

# 后端
docker build -t todolist-backend:latest -f Dockerfile.backend .

# 前端
docker build -t todolist-frontend:latest -f Dockerfile.frontend .
```

## 第二步：导出镜像

```bash
docker save todolist-backend:latest -o /tmp/backend.tar
docker save todolist-frontend:latest -o /tmp/frontend.tar
docker save postgres:17-alpine -o /tmp/postgres.tar
```

## 第三步：确认节点名称映射

K8s 节点名和 Multipass 实例名可能不同。先确认：

```bash
# K8s 节点名（VM 内部 hostname，通常全小写）
multipass exec k3sMaster -- sudo kubectl get nodes -o wide

# Multipass 实例名（multipass transfer/exec 用到的名字）
multipass list
```

如果名称不一致（如 K8s 节点 `k3smaster` vs Multipass 实例 `k3sMaster`），后续步骤中 `NODES` 变量必须用 **Multipass 实例名**：

```bash
# 按 multipass list 的实际名称填写
NODES=(k3sMaster k3sNode1 k3sNode2)
```

## 第四步：分发镜像到所有节点

```bash
# 按实际 Multipass 实例名填写
NODES=(k3sMaster k3sNode1 k3sNode2)

for node in $NODES; do
    echo "==> 分发到 $node"
    multipass transfer /tmp/backend.tar   $node:/tmp/
    multipass transfer /tmp/frontend.tar  $node:/tmp/
    multipass transfer /tmp/postgres.tar  $node:/tmp/
done
```

## 第五步：导入镜像到每个节点

```bash
for node in $NODES; do
    echo "==> 导入镜像到 $node"
    multipass exec $node -- sudo ctr -n k8s.io images import /tmp/backend.tar
    multipass exec $node -- sudo ctr -n k8s.io images import /tmp/frontend.tar
    multipass exec $node -- sudo ctr -n k8s.io images import /tmp/postgres.tar
done
```

> K3s 默认 containerd，`ctr -n k8s.io images import` 是正确的导入命令。

## 第六步：配置存储（可选，仅 PVC 无法绑定时执行）

```bash
# 检查是否有默认 StorageClass
multipass exec k3sMaster -- sudo kubectl get storageclass
# 如果没有标注 "(default)"，PVC 会一直 Pending，需要安装一个

# 安装 rancher/local-path-provisioner
multipass exec k3sMaster -- sudo kubectl apply -f https://raw.githubusercontent.com/rancher/local-path-provisioner/v0.0.30/deploy/local-path-storage.yaml

# 设为默认
multipass exec k3sMaster -- sudo kubectl patch storageclass local-path -p '{"metadata":{"annotations":{"storageclass.kubernetes.io/is-default-class":"true"}}}'
```

## 第七步：部署应用

```bash
cd /Users/thr/Documents/Claude/Projects/todolist-go

# 用 --- 分隔多文件 YAML，通过管道传给 master 上的 kubectl
(for f in k8s/*.yaml; do echo "---"; cat "$f"; done) | multipass exec k3sMaster -- sudo kubectl apply -f -
```

## 第八步：等待就绪

```bash
# 实时观察 Pod 启动
multipass exec k3sMaster -- sudo kubectl -n todolist get pods -w

# 期望看到 7 个 Pod 全部 Running:
# postgres-xxxxxxxxxx-xxxxx   1/1   Running
# backend-xxxxxxxxxx-xxxxx    1/1   Running
# backend-xxxxxxxxxx-xxxxx    1/1   Running
# backend-xxxxxxxxxx-xxxxx    1/1   Running
# frontend-xxxxxxxxxx-xxxxx   1/1   Running
# frontend-xxxxxxxxxx-xxxxx   1/1   Running
```

## 第九步：访问

```bash
# 获取 master 节点 IP
MASTER_IP=$(multipass info k3sMaster --format csv | tail -1 | cut -d',' -f3)

# 浏览器打开: http://$MASTER_IP:30090
echo "http://$MASTER_IP:30090"
```

## 排错

### Pod 一直 Pending

```bash
multipass exec k3sMaster -- sudo kubectl -n todolist describe pod <pod名>
# 看 Events 部分，常见原因：
# - "pod has unbound immediate PersistentVolumeClaims" → 没装 StorageClass，执行第六步
# - "failed to pull image"              → 镜像没导入，回到第三/四步
```

### 后端日志报数据库连接失败

```bash
multipass exec k3sMaster -- sudo kubectl -n todolist logs deployment/backend
# 如果 "waiting for database"，等 30 秒自动重试
# 如果超过 30 秒还失败，检查 postgres Pod 状态
```

### NodePort 访问不到

```bash
# 检查 Service
multipass exec k3sMaster -- sudo kubectl -n todolist get svc frontend-service

# 检查节点防火墙
multipass exec <node名> -- sudo ufw status

# K8s NodePort 默认范围 30000-32767，确保防火墙放行
multipass exec <node名> -- sudo ufw allow 30090
```

---

## 完整操作清单（复制执行）

```bash
# === 本地构建 ===
cd /Users/thr/Documents/Claude/Projects/todolist-go
docker build -t todolist-backend:latest -f Dockerfile.backend .
docker build -t todolist-frontend:latest -f Dockerfile.frontend .

# === 导出镜像 ===
docker save todolist-backend:latest  -o /tmp/backend.tar
docker save todolist-frontend:latest -o /tmp/frontend.tar
docker save postgres:17-alpine       -o /tmp/postgres.tar

# === 设置节点列表（使用 Multipass 实例名，非 K8s 节点名） ===
NODES=(k3sMaster k3sNode1 k3sNode2)
echo "节点: $NODES"

# === 分发镜像 ===
for node in $NODES; do
    echo "==> $node"
    multipass transfer /tmp/backend.tar   $node:/tmp/
    multipass transfer /tmp/frontend.tar  $node:/tmp/
    multipass transfer /tmp/postgres.tar  $node:/tmp/
done

# === 导入镜像（K3s 默认 containerd） ===
for node in $NODES; do
    echo "==> $node"
    multipass exec $node -- sudo ctr -n k8s.io images import /tmp/backend.tar
    multipass exec $node -- sudo ctr -n k8s.io images import /tmp/frontend.tar
    multipass exec $node -- sudo ctr -n k8s.io images import /tmp/postgres.tar
done

# === 部署（YAML 通过管道传给 master） ===
(for f in k8s/*.yaml; do echo "---"; cat "$f"; done) | multipass exec k3sMaster -- sudo kubectl apply -f -

# === 观察启动 ===
multipass exec k3sMaster -- sudo kubectl -n todolist get pods -w
```
