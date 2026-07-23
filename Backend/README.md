# Issue Pilot

Issue Pilot 是一个 GitHub Issue 智能分析与人工审批系统。API 从 GitHub 拉取 Issue，RabbitMQ 将任务交给 Worker，Agent 完成分类和分析；用户确认结果后，Worker 才会将分析作为评论发布回原 Issue。

## 工作流

```text
GitHub Issue -> PENDING -> CLASSIFYING -> ANALYZING
             -> WAITING_APPROVAL -> PUBLISHING -> COMPLETED
```

- MySQL 保存任务和状态，是唯一事实来源。
- Redis 分布式锁避免同一任务并发执行。
- RabbitMQ 提供异步投递、重试和死信队列。
- `version` 字段提供乐观锁保护。
- GitHub 评论包含任务幂等标记，重复消息不会重复发评论。
- 评论成功后保存 `published_comment_url`，前端可直接打开验证。

## 配置

复制 `.env.example` 为 `.env`，填写模型和 GitHub 配置：

```dotenv
AGENT_PROVIDER=openai-compatible
LLM_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
LLM_API_KEY=your-model-key
LLM_MODEL=your-enabled-model-id

GITHUB_TOKEN=your-fine-grained-token
GITHUB_API_URL=https://api.github.com
```

GitHub Fine-grained Token 至少需要目标仓库的 `Metadata: Read` 和 `Issues: Read and write` 权限。不要提交 `.env`，也不要把 Token 放入日志或截图。

## 启动

```powershell
docker compose up -d --build
docker compose ps
```

- 前端：http://localhost:3000
- API：http://localhost:8080
- RabbitMQ 管理界面：http://localhost:15672

## API

检查服务和 GitHub 配置：

```powershell
Invoke-RestMethod http://localhost:8080/health
Invoke-RestMethod http://localhost:8080/api/v1/github/status
```

导入真实 Issue：

```powershell
$task = Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/api/v1/github/issues/import `
  -ContentType "application/json" `
  -Body '{"url":"https://github.com/owner/repository/issues/123"}'
```

查询和批准：

```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/tasks/$($task.id)"
Invoke-RestMethod -Method Post "http://localhost:8080/api/v1/tasks/$($task.id)/approve"
```

批准是真实的外部写入操作。只在确认分析内容和目标 Issue 后执行。完成任务的 `published_comment_url` 指向实际发布的 GitHub 评论。

## 验证

```powershell
D:\develop\go\bin\go.exe test ./...
docker compose config --quiet
```

