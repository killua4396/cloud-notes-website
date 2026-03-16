# 极简云笔记官网

> 极简记录，高效办公

## 项目介绍

这是一个用于展示"极简云笔记"产品的官方网站，支持产品展示、用户注册、下载等功能。

## 技术栈

- **前端**: Vue 3 (CDN引入)
- **后端**: Go + Gin
- **数据库**: SQLite

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/killua4396/cloud-notes-website.git
cd cloud-notes-website
```

### 2. 启动后端

```bash
cd backend
go mod tidy
go run main.go
```

后端服务将在 http://localhost:8080 启动

### 3. 启动前端

直接用浏览器打开 `frontend/index.html` 即可预览：

```bash
# 或者使用 HTTP 服务器
cd frontend
python -m http.server 3000
# 访问 http://localhost:3000
```

## 功能列表

- [x] 首页 Banner + 产品展示
- [x] 核心功能展示（3个功能）
- [x] 产品介绍页面
- [x] 功能特性页面
- [x] 下载注册页面（含表单验证）
- [x] 联系我们页面
- [x] 响应式设计（PC + 移动端）

## API 接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/health | 健康检查 |
| POST | /api/send-code | 发送验证码 |
| POST | /api/register | 用户注册 |

## 项目结构

```
.
├── backend/           # Go 后端
│   ├── main.go        # 主程序
│   └── go.mod         # 依赖
├── frontend/          # 前端
│   ├── index.html     # 入口文件
│   ├── style.css     # 样式
│   └── app.js        # 逻辑
└── README.md         # 项目文档
```

## License

MIT
