# 变更日志

## v0.3.2 - 2026-12-11

记录时间：2026-12-11 Asia/Shanghai

### 修复

- 修复公共层 `cloud/log.Sql.Format` 在查询无参数时仍调用 `fmt.Sprintf` 的问题，避免 SQL 中的字面量百分号被改写为 `%!...`，进而导致阿里云 SLS 返回 400 `SyntaxError`。
- 无参数格式化时不再调用 `fmt.Sprintf`，直接保留 SQL 模板中的取模 `%` 和 `LIKE` 百分号，并将历史 `%%` 写法兼容还原为 `%`。
- 有参数时继续使用原有 `fmt.Sprintf` 行为，保持 `%s`、`%d` 占位符的参数格式化结果不变；同时包含取模和占位符的 SQL 仍按历史约定将取模写成 `%%`。

### 测试

- 新增无参数场景回归测试，覆盖取模运算、`LIKE` 百分号和历史 `%%` 写法。
- 新增取模 `%%` 与 `%s`、`%d` 占位符组合存在的参数格式化测试。
- 保留原有 `%s`、`%d` 参数格式化测试。

### 验证

- `go test ./tests/cloud/log`
- `go test ./cloud/... ./example/... ./pkg/... ./tests/cloud/log ./tests/cloud/config`
- `go test ./...` 已执行；日志及公共包测试通过，但现有阿里云 OSS 集成测试因 bucket 返回 `404 NoSuchBucket` 失败，与本次修复无关。

## v0.3.1 - 2026-12-09

记录时间：2026-12-09 Asia/Shanghai

### 修复

- 修复火山云日志查询结果中的 `Count` 取值错误。`GetLogs` 现在使用 `len(resp.Logs)`，表示本次原始日志查询实际返回的条数；`SelectLogs` 使用 `len(resp.AnalysisResult.Data)`，表示本次分析查询实际返回的数据行数。
- 不再将火山云响应的 `HitCount` 作为 `LogsResult.Count`。`HitCount` 表示检索命中总量，不符合 `cloud/log.LogsResult.Count` 的“本次返回数据量”契约。
- `More` 继续基于修正后的本页返回条数计算，避免命中总量远大于本页数据时给出错误的 `More` 结果。
- 新增回归测试，使用 `HitCount` 与本页条数不同的响应，分别覆盖 `GetLogs` 和 `SelectLogs`。

### 影响范围与升级说明

- `v0.3.1` 之前已发布的版本均受此问题影响，包括 `v0.2.1-alpha` 至 `v0.2.6-alpha` 以及 `v0.3.0`。
- 旧版本不再单独回溯发布修复，使用火山云日志查询且依赖 `LogsResult.Count` 的调用方统一升级到 `v0.3.1`。
- `v0.2.x` 调用方升级到 `v0.3.1` 时，会同时承接 `v0.3.0` 引入的对象存储 `ctx context.Context` 接口变更；日志查询方法签名不变，无需调整 `GetLogs`、`SelectLogs` 的调用参数。

## v0.3.0 - 2026-12-07

记录时间：2026-12-07 Asia/Shanghai

### 变更

- 对象存储 `cloud/storage.Client` 的所有云端操作方法新增首个参数 `ctx context.Context`，覆盖上传、追加上传、分片上传、对象读取、元数据操作、列表、复制、创建和删除。
- 阿里云 OSS 和火山云 TOS 实现将调用方传入的 `ctx` 透传给底层 SDK，移除对象存储请求路径中使用的 `context.TODO()` 和 `context.Background()`。
- 对象存储 `WithOptions` 方法及内部方法调用继续透传同一个 `ctx`，包括追加上传过程中读取对象位置等内部请求。
- 已同步更新对象存储示例、mock 和测试调用方。
- 日志接口及日志 SDK 调用保持不变，不增加 `ctx` 参数；阿里云日志 SDK 和火山云日志 SDK 当前接口不接收 `ctx`。

### 旧版到新版调用迁移

对象存储方法从旧版的无上下文调用：

```go
err := client.PutObjectFromContent(
    bucketName,
    objectName,
    content,
    nil,
    0,
    nil,
)
```

迁移为在第一个参数传入调用链已有的 `ctx`：

```go
err := client.PutObjectFromContent(
    ctx,
    bucketName,
    objectName,
    content,
    nil,
    0,
    nil,
)
```

如果上游暂时没有上下文，可使用：

```go
ctx := context.Background()
```

生产请求应优先使用上游已有的 `ctx`，例如 HTTP/RPC 请求上下文；需要设置超时时可创建派生上下文：

```go
ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
defer cancel()

content, err := client.GetObjectContent(ctx, bucketName, objectName, 0, nil)
```

带 options 的方法同样只是在原参数最前面增加 `ctx`：

```go
err := client.PutObjectFromContentWithOptions(
    ctx,
    bucketName,
    objectName,
    content,
    nil,
    0,
    options,
)
```

日志方法无需迁移，`RegistSql`、`FormatSql`、`SendLog`、`GetLogs` 等方法继续使用原有签名。

### 影响范围

- 这是对象存储公共接口的不兼容变更；外部自行实现 `cloud/storage.Client` 的代码必须为所有云操作方法增加 `ctx context.Context` 参数。
- 外部调用对象存储客户端的代码必须在每次调用时补充 `ctx`。
- `Provider` 等只读取本地客户端属性的方法保持原签名。

### 验证

- `GOCACHE=/private/tmp/go-cloud-adapter-cache go test ./... -run '^$'`
- `go vet ./cloud/... ./example/adapter/...`
- 日志定向测试通过。
- 对象存储测试包编译通过。
- `git diff --check` 通过。

## Released - 2026-08-04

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
