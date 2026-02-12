# 发型会员管理系统

基于 Go + Vue.js 的发型店会员管理系统，使用 SQLite3 本地数据库，支持一键编译为单文件可执行程序，双击即用。

## 功能特性

- **会员管理**：会员的增删改查，支持姓名、性别、年龄、联系方式、余额管理
- **会员列表**：分页展示、关键词搜索（姓名/手机号）、多字段排序、快捷扣费
- **会员详情**：编辑信息、扣费操作（理发/染发/烫发快捷选择）、删除会员、交易流水记录
- **会员充值**：独立充值页面，先搜索会员再充值，支持快捷金额
- **密码保护**：充值密码（4321）、扣费/删除密码（1234），防止误操作
- **逻辑删除**：所有删除为软删除，数据保留用于留痕追溯
- **数据统计**：会员总数、总充值/扣费金额、会员总余额、今日数据统计
- **系统设置**：设置店长手机号、邮箱、默认扣费金额
- **系统日志**：记录所有关键操作（添加/修改/删除会员、充值、扣费、设置修改等）
- **数据备份**：每日 23:00 自动备份，生成 Excel + 数据库文件发送至店长邮箱，支持手动备份和下载
- **数据恢复**：支持上传 Excel 备份文件恢复会员数据，防止电脑损坏导致数据丢失
- **跨平台部署**：一键编译为 Windows / macOS 单文件可执行程序，启动后自动打开浏览器

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go + Gin + GORM |
| 前端 | Vue 3 + Element Plus + Axios |
| 数据库 | SQLite3（纯 Go 驱动，无需安装） |
| 构建工具 | Vite |

## 快速开始

### 方式一：直接使用可执行文件（推荐）

编译后的程序是**单文件、零依赖**的，双击即可运行：

- **Windows**：双击 `hair.exe`
- **macOS**：双击 `hair_arm64.app`（Apple Silicon）或 `hair_amd64.app`（Intel）

启动后会自动打开浏览器访问 http://localhost:8601

### 方式二：从源码运行

#### 环境要求

- Go 1.20+
- Node.js 18+

#### 使用启动脚本

```bash
# 启动（自动安装依赖、构建前端、后台运行）
./start.sh start

# 停止
./start.sh stop

# 重启
./start.sh restart

# 查看状态
./start.sh status
```

#### 手动运行

```bash
# 1. 安装前端依赖并构建
cd frontend && npm install && npm run build && cd ..

# 2. 运行
go mod tidy && go run main.go
```

访问 http://localhost:8601

### 编译可执行文件

```bash
./build.sh
```

编译产物在 `release/` 目录下：
- `hair.exe` — Windows 64位
- `hair_arm64.app` — macOS Apple Silicon
- `hair_amd64.app` — macOS Intel

## 数据备份与恢复

### 自动备份

系统每天 23:00 自动生成备份邮件发送至店长邮箱，附件包含：
- **Excel 文件**：会员信息 + 全部交易记录
- **数据库文件**（hair.db）：完整数据备份

### 数据恢复

电脑损坏后有两种恢复方式：

1. **数据库文件恢复（推荐）**：从邮箱下载 `hair_backup_xxxx.db`，改名为 `hair.db` 放到程序同目录，启动即可，数据 100% 完整
2. **Excel 导入恢复**：打开系统「数据恢复」页面，上传邮箱中的 Excel 备份文件即可恢复

### 邮件配置

SMTP 配置已内置在代码中（`handlers/backup.go`），无需额外设置：

- SMTP 服务器：smtp.qq.com:587
- 发件邮箱：862422385@qq.com

如需修改，请编辑 `handlers/backup.go` 中的 SMTP 常量。

## 项目结构

```
hair/
├── main.go                    # 程序入口（嵌入前端、自动打开浏览器）
├── go.mod                     # Go 依赖管理
├── build.sh                   # 跨平台编译脚本
├── start.sh                   # 启动/停止/重启脚本
├── database/
│   └── database.go            # 数据库初始化与迁移
├── models/
│   └── models.go              # 数据模型（支持软删除）
├── handlers/
│   ├── member.go              # 会员管理接口
│   ├── transaction.go         # 充值/扣费接口
│   ├── settings.go            # 系统设置接口
│   ├── stats.go               # 数据统计接口
│   ├── log.go                 # 系统日志接口
│   ├── backup.go              # 数据备份与邮件
│   └── restore.go             # 数据恢复接口
├── scripts/
│   └── init.sql               # 数据库初始化 SQL（可选）
├── frontend/
│   ├── package.json
│   ├── vite.config.js
│   ├── index.html
│   └── src/
│       ├── main.js
│       ├── App.vue
│       ├── router/index.js
│       ├── api/index.js
│       └── views/
│           ├── Layout.vue         # 主布局
│           ├── MemberList.vue     # 会员列表
│           ├── MemberDetail.vue   # 会员详情
│           ├── Recharge.vue       # 会员充值
│           ├── Statistics.vue     # 数据统计
│           ├── Settings.vue       # 系统设置
│           ├── SystemLog.vue      # 系统日志
│           └── DataRestore.vue    # 数据恢复
└── README.md
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/members | 会员列表（分页/搜索/排序） |
| POST | /api/members | 添加会员（需充值密码） |
| GET | /api/members/:id | 会员详情 |
| PUT | /api/members/:id | 修改会员 |
| POST | /api/members/:id/delete | 删除会员（逻辑删除，需扣费密码） |
| POST | /api/members/:id/recharge | 会员充值（需充值密码） |
| POST | /api/members/:id/deduct | 会员扣费（需扣费密码） |
| GET | /api/members/:id/transactions | 交易记录 |
| GET | /api/settings | 获取设置 |
| PUT | /api/settings | 更新设置 |
| GET | /api/stats | 数据统计 |
| GET | /api/logs | 系统日志 |
| POST | /api/backup | 手动备份 |
| POST | /api/backup/send-email | 备份并发邮件 |
| GET | /api/backup/download | 下载 Excel |
| POST | /api/restore | Excel 导入恢复（需充值密码） |
