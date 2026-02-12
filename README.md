# 发型会员管理系统

基于 Go + Vue.js 的发型店会员管理系统，使用 SQLite3 本地数据库。

## 功能特性

- **系统设置**：设置店长手机号、邮箱、默认扣费金额
- **会员管理**：会员的增删改查，支持姓名、性别、年龄、联系方式、余额管理
- **会员列表**：分页展示、关键词搜索（姓名/手机号）、多字段排序
- **会员详情**：充值和扣费操作，支持默认扣费和自定义金额，完整交易流水记录
- **数据统计**：会员总数、总充值/扣费金额、会员总余额、今日数据统计
- **系统日志**：记录所有关键操作（添加/修改/删除会员、充值、扣费、设置修改等）
- **数据备份**：每日 23:00 自动备份，生成 Excel 发送至店长邮箱，支持手动备份和下载

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go + Gin + GORM |
| 前端 | Vue 3 + Element Plus + Axios |
| 数据库 | SQLite3 |
| 构建工具 | Vite |

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- npm 或 yarn

### 1. 克隆项目

```bash
cd GolandProjects/hair
```

### 2. 安装前端依赖并构建

```bash
cd frontend
npm install
npm run build
cd ..
```

### 3. 安装后端依赖并运行

```bash
go mod tidy
go run main.go
```

### 4. 访问系统

打开浏览器访问 http://localhost:8080

### 开发模式

前端开发时可以使用热更新：

```bash
# 终端1: 启动后端
go run main.go

# 终端2: 启动前端开发服务器
cd frontend
npm run dev
```

前端开发服务器运行在 http://localhost:3000，API 请求会自动代理到后端 8080 端口。

## 邮件配置

邮件 SMTP 配置已内置在代码中（`handlers/backup.go`），无需额外设置环境变量：

- SMTP 服务器：smtp.qq.com:587
- 发件邮箱：862422385@qq.com

如需修改发件邮箱，请编辑 `handlers/backup.go` 中的 SMTP 常量。

## 项目结构

```
hair/
├── main.go                    # 程序入口
├── go.mod                     # Go 依赖管理
├── database/
│   └── database.go            # 数据库初始化与迁移
├── models/
│   └── models.go              # 数据模型定义
├── handlers/
│   ├── member.go              # 会员 CRUD 接口
│   ├── transaction.go         # 充值/扣费接口
│   ├── settings.go            # 系统设置接口
│   ├── stats.go               # 数据统计接口
│   ├── log.go                 # 系统日志接口
│   └── backup.go              # 数据备份与邮件
├── scripts/
│   └── init.sql               # 数据库初始化 SQL（可选）
├── frontend/
│   ├── package.json
│   ├── vite.config.js
│   ├── index.html
│   └── src/
│       ├── main.js            # Vue 入口
│       ├── App.vue
│       ├── router/index.js    # 路由配置
│       ├── api/index.js       # API 接口封装
│       └── views/             # 页面组件
│           ├── Layout.vue
│           ├── MemberList.vue
│           ├── MemberDetail.vue
│           ├── Statistics.vue
│           ├── Settings.vue
│           └── SystemLog.vue
└── README.md
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/members | 会员列表（分页/搜索/排序） |
| POST | /api/members | 添加会员 |
| GET | /api/members/:id | 会员详情 |
| PUT | /api/members/:id | 修改会员 |
| DELETE | /api/members/:id | 删除会员 |
| POST | /api/members/:id/recharge | 会员充值 |
| POST | /api/members/:id/deduct | 会员扣费 |
| GET | /api/members/:id/transactions | 交易记录 |
| GET | /api/settings | 获取设置 |
| PUT | /api/settings | 更新设置 |
| GET | /api/stats | 数据统计 |
| GET | /api/logs | 系统日志 |
| POST | /api/backup | 手动备份 |
| POST | /api/backup/send-email | 备份并发邮件 |
| GET | /api/backup/download | 下载 Excel |
