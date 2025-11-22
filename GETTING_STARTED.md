# GitDock 快速开始指南

本指南将帮助您在几分钟内启动并运行GitDock。

## 前提条件

- Docker 和 Docker Compose (推荐方式)
- 或者: Go 1.21+, Node.js 18+, PostgreSQL 12+

## 方式1: 使用Docker (推荐)

这是最简单的方式，适合快速体验和生产部署。

### 1. 克隆仓库

```bash
git clone https://github.com/yourusername/gitdock.git
cd gitdock
```

### 2. 启动服务

```bash
docker-compose up -d
```

这将启动:
- GitDock后端服务 (端口 8080)
- PostgreSQL数据库

### 3. 访问应用

后端API: http://localhost:8080
健康检查: http://localhost:8080/health

### 4. 创建第一个用户

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "admin123",
    "full_name": "管理员"
  }'
```

## 方式2: 本地开发

适合开发和贡献代码。

### 1. 启动后端

```bash
# 安装依赖
brew install libgit2 pkg-config  # macOS
# 或
sudo apt-get install libgit2-dev pkg-config  # Ubuntu

# 配置数据库
cp config.yaml.example config.yaml
# 编辑 config.yaml 设置数据库连接

# 运行后端
go run cmd/server/main.go
```

### 2. 启动前端

```bash
# 在新终端窗口
cd web
npm install
npm run dev
```

### 3. 访问应用

前端界面: http://localhost:3000
后端API: http://localhost:8080

## 下一步

### 创建仓库

登录后，点击"新建仓库"按钮创建您的第一个Git仓库。

### 创建Issue

在仓库页面，导航到"Issue"标签页创建问题跟踪。

### 运行CI/CD

在"CI/CD"页面，您可以为您的仓库配置和运行持续集成任务。

## 常见问题

### 端口被占用

如果端口8080或3000被占用，可以修改:
- 后端: `config.yaml` 中的 `server.port`
- 前端: `web/vite.config.js` 中的 `server.port`

### 数据库连接失败

检查PostgreSQL是否运行:
```bash
docker-compose ps
```

查看日志:
```bash
docker-compose logs -f gitdock
```

### 前端无法连接后端

确保后端服务在端口8080运行，前端开发服务器会自动代理API请求。

## 生产部署

参考以下文档进行生产环境部署:
- [DEPLOYMENT.md](DEPLOYMENT.md) - 详细部署指南
- [web/README.md](web/README.md) - 前端构建和部署

## 获取帮助

- 查看完整文档: [README.md](README.md)
- 提交Issue: https://github.com/yourusername/gitdock/issues
- API文档: 查看 `test-api.sh` 了解API使用示例

## 截图

### 登录界面
Material Design 3风格的登录界面，支持深色模式。

### 仓库列表
查看和管理您的所有Git仓库。

### Issue跟踪
强大的问题跟踪和任务管理功能。

### CI/CD管道
实时查看构建日志和任务状态。

---

祝您使用愉快！如有问题，欢迎提Issue反馈。
