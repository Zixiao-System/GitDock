# GitDock 快速开始指南

## 1. 使用 Docker Compose（最简单）

```bash
# 克隆项目
cd GitDock

# 启动所有服务（包括PostgreSQL数据库）
docker-compose up -d

# 查看日志
docker-compose logs -f

# 服务现在运行在 http://localhost:8080
```

## 2. 测试 API

```bash
# 健康检查
curl http://localhost:8080/health

# 注册用户
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "admin123456",
    "full_name": "Administrator"
  }'

# 登录获取 Token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123456"
  }'

# 保存返回的 token
export TOKEN="your_jwt_token_here"

# 创建仓库
curl -X POST http://localhost:8080/api/v1/repositories \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-first-repo",
    "description": "My first repository",
    "is_private": false
  }'
```

## 3. 手动安装（Ubuntu/Debian）

```bash
# 安装依赖
sudo apt-get update
sudo apt-get install -y build-essential pkg-config libgit2-dev postgresql

# 安装 Go 1.21+
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# 设置数据库
sudo -u postgres psql
CREATE DATABASE gitdock;
CREATE USER gitdock WITH PASSWORD 'gitdock_password';
GRANT ALL PRIVILEGES ON DATABASE gitdock TO gitdock;
\q

# 配置应用
cp config.yaml.example config.yaml
# 编辑 config.yaml 设置数据库密码和 JWT secret

# 构建
CGO_ENABLED=1 go build -o gitdock ./cmd/server

# 运行
./gitdock
```

## 4. 使用自动安装脚本

```bash
# 运行安装脚本（会自动安装所有依赖）
chmod +x install.sh
./install.sh

# 编辑配置
nano config.yaml

# 启动
./gitdock
```

## 5. 切换到 MSSQL 数据库

编辑 `config.yaml`:

```yaml
database:
  type: mssql  # 改为 mssql

  mssql:
    host: localhost
    port: 1433
    user: sa
    password: YourStrong@Password
    database: gitdock
```

重启应用即可。

## 6. 运行 API 测试

```bash
# 使用测试脚本（需要 jq 工具）
sudo apt-get install jq
chmod +x test-api.sh
./test-api.sh
```

## 7. 停止服务

```bash
# Docker 方式
docker-compose down

# 手动方式
# Ctrl+C 或 kill 进程
```

## 常见问题

### libgit2 找不到
```bash
# Ubuntu/Debian
sudo apt-get install libgit2-dev

# macOS
brew install libgit2

# Alpine
apk add libgit2-dev
```

### 数据库连接失败
- 检查数据库是否运行
- 检查 config.yaml 中的连接信息
- 检查防火墙设置

### 端口被占用
编辑 `config.yaml` 或 `docker-compose.yml` 修改端口号

## 生产环境部署建议

1. 修改默认 JWT secret
2. 使用强密码
3. 启用 HTTPS（使用 Nginx 反向代理）
4. 定期备份数据库
5. 监控日志和性能
6. 限制网络访问

## 下一步

- 阅读完整的 [README.md](README.md)
- 查看 [API 文档](docs/api.md)
- 浏览 [项目摘要](PROJECT_SUMMARY.md)
