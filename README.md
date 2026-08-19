# Settlement Exporter

Settlement Exporter 是一个结算批次导出服务。它把支付、退款事件追加到持久化 journal 中，按批次分页生成 CSV segment，通过 checkpoint 支持取消后的恢复，最后把 durable segment 合并发布为可下载报表和 manifest。

## 业务链路

- `journal` 负责事件追加、索引和分页读取。
- `batch` 负责批次窗口、运行态、暂停态和发布态。
- `exporter` 负责分页读取 journal、缓冲写入 segment、落盘后推进 checkpoint。
- `recovery` 负责在重跑时恢复 batch 与 checkpoint。
- `publisher` 负责校验 durable segment 的连续性并发布最终 `report.csv`。
- `verification` 负责校验 report 与 manifest 的行数、金额和 checksum。

## 本地验证

```bash
go test ./...
go vet ./...
go build ./cmd/settlement-exporter
```

专项回归命令：

```bash
go test ./internal/service -run '^TestCancelledRunThenResumeKeepsAllRows$' -count=1 -v
```
