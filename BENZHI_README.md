# 本质说明

本项目模拟结算系统中的“批次导出”后台任务。任务读取事件 journal，按页生成 CSV segment，把导出进度写入 checkpoint，并在所有 segment durable 后发布最终报表。

本题关注取消和恢复路径中的跨层一致性：当 worker 在 segment 已经落盘、checkpoint 已经推进、但服务尚未发布最终报表时被取消，下一次运行必须把历史 durable segment 和本次新 segment 一起发布，不能只发布本次新生成的 segment。

核心模块：

- `internal/journal`：持久化事件和分页读取。
- `internal/exporter`：缓冲写入 segment，并处理 context 取消。
- `internal/checkpoint`：保存恢复点。
- `internal/recovery`：恢复 batch 与 checkpoint 状态。
- `internal/service`：编排恢复、导出、发布和审计。
- `internal/publisher`：合并 segment 并生成 report/manifest。

固定工具链：

- Go：`go version go1.23.12`
- `go.mod`：`go 1.23`
- `GOTOOLCHAIN=local`
