# Issue Pilot Agent

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-TypeScript-20232A?logo=react&logoColor=61DAFB)
![MySQL](https://img.shields.io/badge/MySQL-8.4-4479A1?logo=mysql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7.4-DC382D?logo=redis&logoColor=white)
![RabbitMQ](https://img.shields.io/badge/RabbitMQ-4.1-FF6600?logo=rabbitmq&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)

一个面向 GitHub Issue 的 Go 后端 + AI Agent 智能分析平台。

用户提交 GitHub Issue URL 后，系统自动获取 Issue 内容，通过 RabbitMQ 将分析任务异步交给 Worker。Worker 调用大模型完成问题分类、优先级判断、摘要和技术方案分析。结果必须经过人工审批，批准后才会作为评论回写到原 GitHub Issue。

## 功能概览

- 导入真实 GitHub Issue，保存仓库、Issue 编号和原始地址
- 使用 OpenAI-compatible API 调用大模型
- 自动生成问题分类、优先级、摘要和技术分析
- RabbitMQ 异步处理、失败重试和死信队列
- Redis 分布式锁避免相同任务并发执行
- MySQL 持久化任务状态并使用 version 乐观锁
- 人工审批控制 GitHub 外部写操作
- GitHub 评论幂等，避免重复发布
- 保存 `published_comment_url`，支持直接查看实际评论
- React + TypeScript 实现任务导入、状态轮询、分析展示和审批
- Docker Compose 一键部署完整环境

## 系统架构

```mermaid
flowchart LR
    U[User] --> F[React Frontend]
    F --> A[Go API]
    A --> G[GitHub REST API]
    A --> M[(MySQL)]
    A --> Q[RabbitMQ]
    Q --> W[Go Worker]
    W --> R[(Redis Lock)]
    W --> L[LLM API]
    W --> M
    W --> G
```

### 任务状态流转

```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> CLASSIFYING
    CLASSIFYING --> ANALYZING
    ANALYZING --> WAITING_APPROVAL
    WAITING_APPROVAL --> PUBLISHING
    PUBLISHING --> COMPLETED
    PENDING --> FAILED
    CLASSIFYING --> FAILED
    ANALYZING --> FAILED
    PUBLISHING --> FAILED
```

## 技术栈

| 模块 | 技术 | 作用 |
|---|---|---|
| 后端 API | Go `net/http` | 创建任务、查询状态、审批和 GitHub 导入 |
| 异步 Worker | Go | 消费消息、调用模型和发布评论 |
| 数据库 | MySQL 8.4 | 保存任务、状态、分析结果和评论地址 |
| 分布式锁 | Redis 7.4 | 防止任务重复处理 |
| 消息队列 | RabbitMQ 4.1 | 异步投递、重试和死信处理 |
| Agent | OpenAI-compatible API | Issue 分类和技术分析 |
| 前端 | React + TypeScript + Vite | 任务工作台和人工审批 |
| 部署 | Docker Compose | 编排全部应用和基础设施服务 |

## 可靠性设计

### 异步解耦

API 不同步等待大模型结果。创建任务后立即写入 MySQL 并投递 RabbitMQ 消息，由 Worker 在后台完成耗时分析。

### 并发控制

- Redis 锁确保同一任务同一时间只有一个 Worker 执行。
- MySQL `version` 字段实现乐观锁，避免并发更新覆盖任务状态。

### 失败处理

- 模型或 GitHub API 调用失败时记录明确错误信息。
- RabbitMQ 消息支持有限次数重试。
- 超过重试次数的消息进入死信队列，便于人工排查。

### 评论幂等

GitHub 评论包含不可见的任务标记：

```html
<!-- issue-pilot-task:task-id -->
```

发布前会检查已有评论。相同任务已经发布时，不会产生重复评论，而是返回原评论地址。

## 项目结构

```text
Issue-Pilot/
├── Backend/
│   ├── application/          # 用例编排和端口定义
│   ├── cmd/api/              # HTTP API 入口
│   ├── cmd/worker/           # RabbitMQ Worker 入口
│   ├── domain/task/          # Task 实体与状态机
│   ├── infra/agent/          # 规则 Agent 和模型适配器
│   ├── infra/github/         # GitHub Issue 与评论客户端
│   ├── infra/mysql/          # MySQL 仓储和结构升级
│   ├── infra/rabbitmq/       # 队列、重试与死信处理
│   ├── infra/redis/          # 分布式锁
│   ├── interfaces/httpapi/   # HTTP 路由与中间件
│   ├── migrations/           # 数据库初始化脚本
│   └── docker-compose.yml
├── Frontend/
│   ├── src/                  # React 页面、API 和类型定义
│   ├── nginx.conf            # 生产反向代理配置
│   └── Dockerfile
├── .gitignore
└── README.md
```

## 快速开始

### 1. 准备配置

```powershell
cd Backend
Copy-Item .env.example .env
```

编辑 `Backend/.env`：

```dotenv
AGENT_PROVIDER=openai-compatible
LLM_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
LLM_API_KEY=your-model-key
LLM_MODEL=your-enabled-model-id

GITHUB_TOKEN=your-fine-grained-token
GITHUB_API_URL=https://api.github.com
```

GitHub Fine-grained Token 需要目标仓库的权限：

```text
Repository access: 目标仓库
Issues: Read and write
Metadata: Read-only
```

### 2. 启动服务

```powershell
docker compose up -d --build
docker compose ps
```

### 3. 访问应用

| 服务 | 地址 |
|---|---|
| Issue Pilot 前端 | http://localhost:3000 |
| API 健康检查 | http://localhost:8080/health |
| RabbitMQ 管理台 | http://localhost:15672 |

## API 示例

### 检查服务

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/api/v1/github/status
```

### 导入 GitHub Issue

```powershell
$task = Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/v1/github/issues/import `
  -ContentType application/json `
  -Body '{"url":"https://github.com/owner/repository/issues/123"}'
```

### 查询与审批

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/tasks/$($task.id)"
Invoke-RestMethod `
  -Method Post `
  -Uri "http://localhost:8080/api/v1/tasks/$($task.id)/approve"
```

审批会触发真实的 GitHub 评论写入，请先确认目标 Issue 和模型分析内容。

## 本地验证

```powershell
cd Backend
go test ./...
docker compose config --quiet

cd ../Frontend
npm install
npm run build
```

## 安全说明

- 不要提交 `Backend/.env`。
- 不要在 Issue、日志或截图中展示 API Key 和 GitHub Token。
- 仓库只提供不包含真实密钥的 `.env.example`。
- 生产部署应更换 MySQL 和 RabbitMQ 默认密码。
- 不应将 MySQL、Redis 和 RabbitMQ 端口直接暴露到公网。

## 后续规划

- GitHub Webhook 自动触发新 Issue 分析
- 用户认证和仓库级权限控制
- 失败任务重新执行与任务列表查询
- Prometheus 指标、结构化日志和链路追踪
- Testcontainers 集成测试
- 支持更多模型提供商和 Agent 工具调用

## License

本项目采用 MIT License，适合学习、二次开发和技术交流。
