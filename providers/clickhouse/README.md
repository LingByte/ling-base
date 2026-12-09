# providers/clickhouse

基于官方驱动 [`clickhouse-go/v2`](https://github.com/ClickHouse/clickhouse-go) 的 ClickHouse 客户端封装。

**配置一律由调用方传入**，本包不读环境变量。

## 覆盖能力

| 类别 | API |
|---|---|
| 连接 | `New` / `OpenDSN` / `OpenDB` / `OpenDBDSN` / `ParseDSN` / `Ping` / `Close` / `Stats` |
| 配置 | Native/HTTP、TLS、JWT、压缩(含 Level)、连接池、ConnOpenStrategy、HTTP headers/proxy/path、Dial hooks、ClientInfo、`slog` Logger |
| 查询 | `Exec` / `Query` / `QueryRow` / `Select` / `ScanStruct` / `Iterate` / `Count` |
| 参数 | `Named` / `DateNamed` / `WithParameters`（`{name:Type}`） |
| 批量 | `PrepareBatch` / `InsertBatch` / `InsertStructs` / `InsertColumnar` / `FlushingInsertBatch` / `WithReleaseConnection` / `WithCloseOnFlush` |
| 异步 | `AsyncContext` / `SyncInsertContext` / `AsyncExec` / `AsyncInsertBatch` |
| Context | `WithSettings` / `WithProgress` / `WithProfileInfo` / `WithLogs` / `WithQueryID` / `WithQuotaKey` / `WithJWT` / `WithBlockBufferSize` / `WithClientInfo` |
| 格式流 | `QueryFormat` / `InsertFormat` / `QueryJSONEachRow` / `InsertJSONEachRow`（HTTP） |
| Schema | `EnsureDatabase` / `DropDatabase` / `DatabaseExists` / `TableExists` / `OptimizeTable` / `TruncateTable` / `KillQuery` |

## 快速开始

```bash
go get github.com/LingByte/ling-base/providers/clickhouse
```

```go
c, err := clickhouse.New(clickhouse.Config{
    Addr:       []string{"127.0.0.1:9000"},
    Database:   "analytics",
    Username:   "default",
    Password:   "secret",
    Protocol:   clickhouse.ProtocolNative,
    AppName:    "my-app",
    AppVersion: "1.0.0",
})
defer c.Close()

_ = c.EnsureDatabase(ctx, "analytics")
_ = c.Exec(ctx, `CREATE TABLE IF NOT EXISTS events (
  id UInt64, name String, ts DateTime64(3)
) ENGINE = MergeTree ORDER BY (ts, id)`)

// 结构体批量
type Event struct {
    ID   uint64    `ch:"id"`
    Name string    `ch:"name"`
    TS   time.Time `ch:"ts"`
}
_ = c.InsertStructs(ctx, `INSERT INTO events`, &Event{ID: 1, Name: "hi", TS: time.Now()})

// 服务端参数化（防注入）
ctx = clickhouse.WithParameters(ctx, map[string]string{"id": "1"})
var rows []Event
_ = c.Select(ctx, &rows, `SELECT id, name, ts FROM events WHERE id = {id:UInt64}`)

// 异步小批量 / 强制同步
_ = c.AsyncExec(ctx, true, `INSERT INTO events VALUES (?, ?, now())`, uint64(2), "async")
_ = c.Exec(clickhouse.SyncInsertContext(ctx), `INSERT INTO events VALUES (?, ?, now())`, uint64(3), "sync")
```

应用侧把 YAML/ENV 映射成 `Config` 再 `New`；未配置或 `Ping` 失败时走主库即可。
