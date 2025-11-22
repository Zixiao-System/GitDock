# GitDock 部署指南

## 目录
1. [AWS EC2 部署](#aws-ec2-部署)
2. [Docker 部署](#docker-部署)
3. [Kubernetes 部署](#kubernetes-部署)
4. [监控和日志](#监控和日志)
5. [备份策略](#备份策略)

## AWS EC2 部署

### 实例规格

**最小配置（开发/测试）**
- 实例类型: t2.micro
- vCPU: 1
- 内存: 1 GB
- 存储: 10 GB gp3

**推荐配置（小团队生产环境）**
- 实例类型: t3.small
- vCPU: 2
- 内存: 2 GB
- 存储: 20 GB gp3

### 步骤 1: 启动 EC2 实例

```bash
# 使用 AWS CLI
aws ec2 run-instances \
  --image-id ami-0c55b159cbfafe1f0 \  # Ubuntu 22.04
  --instance-type t2.micro \
  --key-name your-key-pair \
  --security-group-ids sg-xxxxxx \
  --subnet-id subnet-xxxxxx
```

### 步骤 2: 配置安全组

开放以下端口：
- 22 (SSH)
- 80 (HTTP)
- 443 (HTTPS)
- 8080 (GitDock API - 可选，建议通过反向代理)

### 步骤 3: 连接并安装

```bash
# SSH 连接
ssh -i your-key.pem ubuntu@your-ec2-ip

# 使用安装脚本
git clone https://github.com/yourusername/gitdock.git
cd gitdock
chmod +x install.sh
./install.sh
```

### 步骤 4: 配置 Nginx 反向代理

```bash
# 安装 Nginx
sudo apt-get install nginx

# 创建配置文件
sudo nano /etc/nginx/sites-available/gitdock
```

Nginx 配置：

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

启用站点：

```bash
sudo ln -s /etc/nginx/sites-available/gitdock /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl restart nginx
```

### 步骤 5: 配置 SSL/TLS

```bash
# 安装 Certbot
sudo apt-get install certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d your-domain.com

# 自动续期
sudo crontab -e
# 添加: 0 0 * * * certbot renew --quiet
```

### 步骤 6: 设置系统服务

```bash
# 创建 systemd 服务
sudo nano /etc/systemd/system/gitdock.service
```

服务配置：

```ini
[Unit]
Description=GitDock Server
After=network.target postgresql.service

[Service]
Type=simple
User=ubuntu
WorkingDirectory=/home/ubuntu/gitdock
ExecStart=/home/ubuntu/gitdock/gitdock
Restart=on-failure
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable gitdock
sudo systemctl start gitdock
sudo systemctl status gitdock
```

## Docker 部署

### 使用 Docker Compose（推荐）

```bash
# 克隆仓库
git clone https://github.com/yourusername/gitdock.git
cd gitdock

# 修改 docker-compose.yml 中的密码和密钥
nano docker-compose.yml

# 启动
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止
docker-compose down
```

### 单独使用 Docker

```bash
# 构建镜像
docker build -t gitdock:latest .

# 运行 PostgreSQL
docker run -d \
  --name gitdock-db \
  -e POSTGRES_USER=gitdock \
  -e POSTGRES_PASSWORD=secure_password \
  -e POSTGRES_DB=gitdock \
  -v gitdock-db:/var/lib/postgresql/data \
  postgres:15-alpine

# 运行 GitDock
docker run -d \
  --name gitdock-app \
  --link gitdock-db:postgres \
  -p 8080:8080 \
  -e GITDOCK_DATABASE_POSTGRESQL_HOST=postgres \
  -e GITDOCK_DATABASE_POSTGRESQL_PASSWORD=secure_password \
  -e GITDOCK_JWT_SECRET=your-secret-key \
  -v gitdock-repos:/app/repositories \
  gitdock:latest
```

## Kubernetes 部署

### 创建部署配置

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gitdock
spec:
  replicas: 2
  selector:
    matchLabels:
      app: gitdock
  template:
    metadata:
      labels:
        app: gitdock
    spec:
      containers:
      - name: gitdock
        image: gitdock:latest
        ports:
        - containerPort: 8080
        env:
        - name: GITDOCK_DATABASE_POSTGRESQL_HOST
          value: postgres-service
        - name: GITDOCK_JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: gitdock-secrets
              key: jwt-secret
        volumeMounts:
        - name: repos
          mountPath: /app/repositories
      volumes:
      - name: repos
        persistentVolumeClaim:
          claimName: gitdock-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: gitdock-service
spec:
  selector:
    app: gitdock
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

应用配置：

```bash
kubectl apply -f deployment.yaml
```

## 监控和日志

### 日志查看

```bash
# Systemd 服务
sudo journalctl -u gitdock -f

# Docker
docker-compose logs -f gitdock

# Kubernetes
kubectl logs -f deployment/gitdock
```

### Prometheus 监控

添加到 GitDock（需要扩展代码）：

```go
// 添加 prometheus 端点
import "github.com/prometheus/client_golang/prometheus/promhttp"

router.GET("/metrics", gin.WrapH(promhttp.Handler()))
```

### 健康检查

```bash
# 基本健康检查
curl http://localhost:8080/health

# 数据库连接检查
curl http://localhost:8080/health/db
```

## 备份策略

### PostgreSQL 备份

```bash
# 创建备份脚本
cat > backup.sh << 'SCRIPT'
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups"
mkdir -p $BACKUP_DIR

# 数据库备份
docker exec gitdock-postgres pg_dump -U gitdock gitdock > \
  $BACKUP_DIR/gitdock_db_$DATE.sql

# 仓库备份
tar -czf $BACKUP_DIR/gitdock_repos_$DATE.tar.gz ./repositories

# 删除 7 天前的备份
find $BACKUP_DIR -name "*.sql" -mtime +7 -delete
find $BACKUP_DIR -name "*.tar.gz" -mtime +7 -delete
SCRIPT

chmod +x backup.sh

# 添加到 crontab（每天凌晨 2 点）
crontab -e
# 添加: 0 2 * * * /path/to/backup.sh
```

### 恢复

```bash
# 恢复数据库
docker exec -i gitdock-postgres psql -U gitdock gitdock < backup.sql

# 恢复仓库
tar -xzf gitdock_repos_backup.tar.gz
```

## 性能优化

### 数据库优化

```yaml
# PostgreSQL 配置调优（config.yaml）
database:
  postgresql:
    max_conns: 20  # 增加连接数
    min_conns: 5
```

### 应用层缓存

使用 Redis（需要扩展代码）：

```bash
docker run -d --name redis -p 6379:6379 redis:alpine
```

### 负载均衡

使用 Nginx 多实例：

```nginx
upstream gitdock_backend {
    server gitdock1:8080;
    server gitdock2:8080;
    server gitdock3:8080;
}

server {
    location / {
        proxy_pass http://gitdock_backend;
    }
}
```

## 安全加固

1. **防火墙配置**
```bash
sudo ufw enable
sudo ufw allow 22
sudo ufw allow 80
sudo ufw allow 443
```

2. **定期更新**
```bash
sudo apt-get update
sudo apt-get upgrade
```

3. **密钥管理**
- 使用强 JWT 密钥
- 定期轮换密钥
- 使用环境变量存储敏感信息

4. **限流**
使用 Nginx 限流：

```nginx
limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;

location /api/ {
    limit_req zone=api burst=20;
    proxy_pass http://localhost:8080;
}
```

## 故障排查

### 常见问题

1. **数据库连接失败**
```bash
# 检查数据库状态
sudo systemctl status postgresql
# 检查连接字符串
cat config.yaml | grep postgres
```

2. **libgit2 错误**
```bash
# 重新安装 libgit2
sudo apt-get install --reinstall libgit2-dev
```

3. **内存不足**
```bash
# 检查内存使用
free -h
# 添加 swap（临时方案）
sudo fallocate -l 2G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
```

## 监控仪表板

推荐使用 Grafana + Prometheus 监控：

- API 响应时间
- 数据库连接数
- 内存使用
- CPU 使用
- 磁盘 I/O
- 活跃用户数
- 仓库数量
- CI 任务队列

## 更多资源

- [AWS EC2 文档](https://docs.aws.amazon.com/ec2/)
- [Docker 文档](https://docs.docker.com/)
- [Kubernetes 文档](https://kubernetes.io/docs/)
- [PostgreSQL 调优](https://wiki.postgresql.org/wiki/Performance_Optimization)
