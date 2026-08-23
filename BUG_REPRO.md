# 修复前故障复现（Docker）

## 项目与标准命令
Meteor Trace 是一个面向天文观测站的本地 HTTP 服务，用于接收观测会话、遥测包和观测摘要。

标准构建命令：

```bash
go build ./...
```

## 环境构建与编译

在 Go 1.26.2 环境中执行 `go build ./...`，命令成功完成，无编译错误。

## 故障触发步骤

在初始代码上执行定向复现命令：

```bash
go test -count=1 -run TestLowSignalSummaryReportsRisk ./internal/api
```

该场景创建会话，提交一个信号值为 0.25 的遥测包，然后读取摘要，检查弱信号计数和风险标记。

## 实际错误输出

```text
{"time":"2026-08-23T08:18:12.773362+08:00","level":"INFO","msg":"session created","id":"low-signal"}
--- FAIL: TestLowSignalSummaryReportsRisk (0.00s)
    regression_low_signal_summary_api_test.go:46: low_signal_count=0, want 1
FAIL
FAIL	example.com/meteortrace/internal/api	0.760s
FAIL
```

## 期望行为

单个弱信号样本应计入 `low_signal_count`，摘要风险中应包含 `LOW_SIGNAL`；正常信号样本的现有摘要行为应保持不变。
