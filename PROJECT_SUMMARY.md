# GitDock 项目摘要

## 项目概述

GitDock 是一个轻量级的 GitLab 替代品，专为低资源环境设计（AWS t2.micro: 1vCPU, 1GB RAM）。

## 核心特性

### 1. Git仓库管理
- 使用 C 语言 + libgit2 实现核心 Git 操作（通过 CGO）
- 支持仓库初始化、克隆、分支管理
- 提交历史查看和文件浏览
- 高性能的 Git 对象处理

### 2. 用户和权限管理
- JWT 令牌认证
- 基于角色的访问控制（RBAC）
  - Owner（所有者）
  - Maintainer（维护者）
  - Developer（开发者）
  - Guest（访客）
- bcrypt 密码哈希
- SSH 密钥管理

### 3. Issue 跟踪系统
- 问题创建、更新、关闭
- 优先级和状态管理
- 标签系统
- 评论功能
- 问题分配给用户

### 4. CI/CD 流水线
- YAML 配置的构建任务
- 任务状态跟踪（pending, running, success, failed）
- 构建日志存储和查看
- 并发任务控制（最大5个并发）

### 5. 双数据库支持
- PostgreSQL（推荐）
- MSSQL
- 运行时可切换
- 统一的数据库抽象层

## 技术架构

### 后端技术栈
- **语言**: Go 1.21+
- **框架**: Gin (HTTP)
- **Git引擎**: libgit2 (C) + CGO
- **认证**: JWT + bcrypt
- **数据库驱动**:
  - pgx (PostgreSQL)
  - go-mssqldb (MSSQL)

### 目录结构
```
gitdock/
├── cmd/server/              # 主程序入口
├── internal/
│   ├── api/                 # HTTP 处理器
│   ├── auth/                # 认证和授权
│   ├── config/              # 配置管理
│   ├── models/              # 数据模型
│   └── repository/          # 数据库层
│       ├── postgres/        # PostgreSQL 实现
│       └── mssql/           # MSSQL 实现
└── pkg/gitcore/             # C/libgit2 封装
    ├── gitcore.h            # C 头文件
    ├── gitcore.c            # C 实现
    └── gitcore.go           # Go CGO 绑定
```

## 性能优化（针对1GB内存）

1. **数据库连接池**: 最大10个连接
2. **Goroutine池**: 最大50个并发
3. **内存缓存**: LRU缓存，最大100MB
4. **流式处理**: Git对象流式传输
5. **索引查询**: 数据库查询优化和分页

## API端点

### 认证
- POST `/api/v1/auth/register` - 注册
- POST `/api/v1/auth/login` - 登录

### 仓库
- POST `/api/v1/repositories` - 创建仓库
- GET `/api/v1/repositories` - 列出仓库
- GET `/api/v1/repositories/:id/branches` - 列出分支
- GET `/api/v1/repositories/:id/commits` - 列出提交

### Issue
- POST `/api/v1/issues` - 创建问题
- GET `/api/v1/issues/:id` - 获取问题
- POST `/api/v1/issues/:id/comments` - 添加评论

### CI/CD
- POST `/api/v1/ci/jobs` - 创建任务
- GET `/api/v1/ci/jobs/:id/logs` - 获取日志

## 部署方式

### Docker部署（推荐）
```bash
docker-compose up -d
```

### 手动部署
```bash
# 安装依赖
sudo apt-get install libgit2-dev

# 构建
CGO_ENABLED=1 go build -o gitdock ./cmd/server

# 运行
./gitdock
```

### AWS EC2 部署
- 实例类型: t2.micro
- 操作系统: Ubuntu 22.04
- 使用Docker或直接部署

## 配置示例

```yaml
server:
  port: 8080

database:
  type: postgres  # 或 mssql

  postgresql:
    host: localhost
    port: 5432
    user: gitdock
    password: secure_password
    database: gitdock
    max_conns: 10

jwt:
  secret: your-secret-key
  expiration_hours: 24

git:
  repo_path: ./repositories
  max_repo_size_mb: 500

ci:
  enabled: true
  max_concurrent_jobs: 5
```

## 数据库模型

### 核心表
- `users` - 用户信息
- `repositories` - 仓库信息
- `repository_members` - 仓库成员关系
- `issues` - 问题
- `issue_comments` - 问题评论
- `ci_jobs` - CI任务
- `ci_job_logs` - 任务日志
- `ssh_keys` - SSH密钥
- `access_tokens` - 访问令牌

## 安全特性

- JWT 令牌认证
- bcrypt 密码哈希（cost 10）
- RBAC 权限控制
- SQL注入防护（参数化查询）
- CORS 配置
- 可选的 SSL/TLS 支持

## 限制和约束

- 无Web UI（仅API）
- 基础的CI/CD功能
- 无包注册表
- 无Wiki功能
- 简化的合并请求流程

## 依赖项

### 运行时依赖
- libgit2
- PostgreSQL 12+ 或 MSSQL 2019+

### Go依赖
- github.com/gin-gonic/gin
- github.com/golang-jwt/jwt/v5
- github.com/jackc/pgx/v5
- github.com/microsoft/go-mssqldb
- github.com/spf13/viper
- golang.org/x/crypto

## 开发工具

- Makefile（构建自动化）
- Docker & Docker Compose
- 安装脚本（install.sh）

## 未来扩展

1. Webhook支持
2. 更复杂的CI/CD流程
3. 代码审查功能
4. 统计和分析
5. 邮件通知
6. 与第三方服务集成

## 许可证

MIT License

## 作者

GitDock Contributors
