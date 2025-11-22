# GitDock Web UI

GitDock的现代化Web前端界面，采用Vue 3 + MDUI (Material Design 3)构建。

## 技术栈

- **框架**: Vue 3 (Composition API)
- **UI组件库**: MDUI v2 (Material Design 3)
- **状态管理**: Pinia
- **路由**: Vue Router
- **HTTP客户端**: Axios
- **构建工具**: Vite

## 功能特性

- ✅ **用户认证**: 登录、注册、JWT token管理
- ✅ **仓库管理**: 创建、查看、编辑、删除仓库
- ✅ **分支管理**: 查看、创建、删除分支
- ✅ **提交历史**: 浏览仓库提交记录
- ✅ **Issue跟踪**: 创建、管理、评论Issue
- ✅ **CI/CD管道**: 查看、运行CI/CD任务和日志
- ✅ **用户管理**: 查看系统用户列表
- ✅ **个人资料**: 管理个人账户信息
- ✅ **深色模式**: 支持明暗主题切换
- ✅ **响应式设计**: 适配移动端和桌面端

## 快速开始

### 安装依赖

```bash
cd web
npm install
```

### 开发模式

```bash
npm run dev
```

应用将在 `http://localhost:3000` 启动，API代理到 `http://localhost:8080`

### 生产构建

```bash
npm run build
```

构建文件将输出到 `dist/` 目录

### 预览生产构建

```bash
npm run preview
```

## 项目结构

```
web/
├── public/              # 静态资源
├── src/
│   ├── assets/         # 样式和静态文件
│   │   └── styles.css  # 全局样式
│   ├── components/     # 可复用组件
│   ├── router/         # 路由配置
│   │   └── index.js    # 路由定义
│   ├── services/       # API服务
│   │   ├── api.js      # Axios实例
│   │   └── index.js    # API服务函数
│   ├── stores/         # Pinia状态管理
│   │   ├── auth.js     # 认证状态
│   │   └── repository.js # 仓库状态
│   ├── views/          # 页面组件
│   │   ├── auth/       # 认证页面
│   │   ├── repositories/ # 仓库页面
│   │   ├── issues/     # Issue页面
│   │   ├── ci/         # CI/CD页面
│   │   ├── users/      # 用户页面
│   │   └── Layout.vue  # 主布局
│   ├── App.vue         # 根组件
│   └── main.js         # 应用入口
├── index.html          # HTML模板
├── vite.config.js      # Vite配置
└── package.json        # 项目依赖
```

## 环境配置

### API代理

开发环境下，Vite会自动将 `/api` 请求代理到后端服务器。在 `vite.config.js` 中配置：

```javascript
server: {
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true
    }
  }
}
```

### 生产部署

生产环境需要配置Nginx或其他Web服务器来处理API代理：

```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /path/to/gitdock/web/dist;
    index index.html;

    # 前端路由
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API代理
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

## MDUI组件使用

本项目使用MDUI v2作为UI组件库，基于Web Components标准。主要组件包括：

### 布局组件
- `<mdui-layout>` - 页面布局容器
- `<mdui-top-app-bar>` - 顶部导航栏
- `<mdui-navigation-drawer>` - 侧边导航抽屉

### 表单组件
- `<mdui-text-field>` - 文本输入框
- `<mdui-select>` - 下拉选择器
- `<mdui-checkbox>` - 复选框
- `<mdui-button>` - 按钮
- `<mdui-button-icon>` - 图标按钮

### 展示组件
- `<mdui-card>` - 卡片容器
- `<mdui-list>` - 列表
- `<mdui-chip>` - 标签
- `<mdui-avatar>` - 头像
- `<mdui-icon>` - 图标

### 反馈组件
- `<mdui-dialog>` - 对话框
- `<mdui-snackbar>` - 消息提示
- `<mdui-linear-progress>` - 线性进度条
- `<mdui-circular-progress>` - 圆形进度条

详细文档: https://www.mdui.org/zh-cn/docs/2/

## 主题定制

应用支持明暗主题切换，使用MDUI的主题系统：

```javascript
import { setTheme } from 'mdui'

// 设置主题
setTheme('dark')  // 或 'light'
```

## API集成

所有API调用都通过 `services/index.js` 中定义的服务函数：

```javascript
import { repositoryService } from '@/services'

// 获取仓库列表
const repos = await repositoryService.list()

// 创建仓库
const newRepo = await repositoryService.create({
  name: 'my-repo',
  description: 'My awesome project',
  is_private: false
})
```

## 状态管理

使用Pinia进行状态管理：

```javascript
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

// 登录
await authStore.login(username, password)

// 获取当前用户
const user = authStore.user

// 登出
authStore.logout()
```

## 路由导航

路由配置在 `router/index.js`，包含认证守卫：

```javascript
// 受保护的路由需要登录
meta: { requiresAuth: true }

// 公开路由（如登录页）
meta: { requiresAuth: false }
```

## 开发建议

1. **组件命名**: 使用PascalCase命名Vue组件
2. **API调用**: 始终使用try-catch处理错误
3. **加载状态**: 为异步操作提供加载指示器
4. **错误提示**: 使用snackbar显示错误信息
5. **响应式**: 使用MDUI的响应式工具类和断点

## 浏览器支持

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

需要支持Web Components和ES2020+特性。

## License

MIT License
