# Bug 复现说明

## 目标 Bug

Bug ID：`PC02-WORKER-C-settlement-exporter-checkpoint-cancel-001`

旧实现中，`service.RunBatch` 恢复后只把本次 `exporter.Run` 返回的新 segment 交给 `publisher.Publish`。如果上一轮运行已经把前半页 segment 写入磁盘，并且 checkpoint 已经推进，但随后 context 被取消，下一轮会从 checkpoint 后继续导出，最终发布时丢掉上一轮已经 durable 的 segment。

用户可见症状是：取消后重跑成功返回 published，但 `report.csv` 缺少前半页结算行，金额合计也少。

## 专项命令

```bash
go test ./internal/service -run '^TestCancelledRunThenResumeKeepsAllRows$' -count=1 -v
```

含 Bug baseline 上该命令应失败，修复后应通过。

## 修复要求

修复应保证：

- segment 文件在 checkpoint 前后都保持 durable。
- 恢复运行时，历史 durable segment 必须与本轮新 segment 一起进入 publication。
- context 取消仍然向上返回错误，并把 batch 标记为 paused。
- 不修改测试、`go.mod`、README、BUG_REPRO、BENZHI 文件、Dockerfile 或构建脚本。
