# 变更日志

## Unreleased - 2026-08-04

记录时间：2026-08-04 Asia/Shanghai

### 修复

- 阿里云 OSS 客户端初始化时透传 `Config.Endpoint` 到 SDK，支持显式使用公网、内网、自定义域名等 OSS 访问节点。

### 验证

- `go test ./tests/cloud/storage -run TestAliyunClientUsesConfiguredEndpoint -v`

## v0.2.5-alpha - 2026-06-23

记录时间：2026-06-23 Asia/Shanghai

### 变更

- 日志 `Producer` / `Client` 接口新增 typed options/state 方法：`SendLogWithOptions`、`SendLogsWithOptions`、`GetLogsWithOptions`、`SelectLogsWithOptions`。
- 存储 `Client` 接口新增 Put / Append / Multipart / Copy / MkIfNx 的 `WithOptions` 方法。
- 新增 `LogQueryState`、`LogQueryOptions`、`LogSendOptions`、`ObjectOptions`、`MultipartOptions`、`AppendObjectState`，用于收敛原 `extra map[string]any` 中的字符串 key。
- `extra map[string]any` 仍保留为兼容入口，但业务侧推荐使用 typed options/state 接口方法。

### 测试

- 新增日志 typed options/state 单测，覆盖 extra 构建、查询状态回写、发送选项透传。
- 新增存储 typed options/state 单测，覆盖对象选项、分片选项、append CRC 状态回写。
- 新增接口方法覆盖测试，确认阿里云和火山云实现都满足扩展后的接口方法集。

### 文档

- README 和日志/存储设计文档更新为接口方法示例。
- 不再推荐包级 helper 或业务侧手写 `map[string]any` 作为常规用法。

### 验证

- `go test ./tests/cloud/log -count=1 -v`
- `go test ./tests/cloud/storage -run 'Provider|Offline|Method|Nil|Credentials|Options|State|Helpers' -count=1 -v`
- `go test ./... -count=1 -timeout=15m`

### 注意事项

- 这是兼容增强，但扩展了公开接口方法集；外部如果自行实现 `cloud/log.Client`、`cloud/log.Producer` 或 `cloud/storage.Client`，升级到 `v0.2.5-alpha` 后需要补齐新增方法。
- 旧 `extra` 方法仍可用，适合作为兼容或高级扩展入口。

## v0.2.4-alpha - 2026-06-22

记录时间：2026-06-22 Asia/Shanghai

### 变更

- 日志消费者启动方法 `Consumer.Start()` 改为返回 error，调用方可以自行处理启动失败。
- 日志分析查询分页 SQL 按云厂商分流：阿里云 SLS 使用 `LIMIT offset, limit`，火山云 TLS 使用官方声明的 `OFFSET offset LIMIT limit`。
- 存储测试改为从 `tests/cloud/config` 读取云配置，不再依赖进程环境变量。

### 修复

- 修复火山云日志消费者启动失败时通过 `log.Fatalf` 直接退出进程的问题。
- 修复阿里云 OSS `ReadObjectHead` 解析 Expires 时使用错误时间格式的问题，改为使用 HTTP 时间格式。
- 修复火山云存储示例中的输出语句，避免 `go test ./...` 因 vet/build 检查失败。

### 测试

- 新增并完善真实云存储测试清理逻辑，测试结束后会删除测试对象和目录。
- 新增默认跳过的真实云日志集成测试，可通过 `GO_CLOUD_ADAPTER_REAL_LOG_TEST=1` 显式启用。
- 新增 `WithLimit` 和 `WithOffsetLimit` 的分页 SQL 单元测试，并覆盖非法 offset/limit 场景。
- 新增阿里云 OSS `ReadObjectHead` 测试覆盖。

### 文档

- 更新日志适配设计文档，说明不同云厂商使用不同分页 SQL；虽然实测火山云兼容 `LIMIT offset, limit`，适配层仍采用官方声明的 `OFFSET offset LIMIT limit`。

### 验证

- `go test ./tests/cloud/log -count=1 -v`
- `go test ./tests/cloud/storage -run 'Provider|Offline|Method|Nil|Credentials' -count=1 -v`
- `go test ./... -count=1 -timeout=15m`

### 注意事项

- 真实云日志集成测试默认跳过，必须通过 `GO_CLOUD_ADAPTER_REAL_LOG_TEST=1` 显式启用。
- 除非项目明确允许，否则不要将 `tests/cloud/config/env.local.go` 中的本地敏感云配置作为 release 内容提交。
