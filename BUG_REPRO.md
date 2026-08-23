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
go test -count=1 -run TestClosedSessionSummaryReportsClosedStatus ./internal/api
```

该场景创建并关闭一个观测会话，然后读取摘要，检查响应中的生命周期状态。

## 实际错误输出

```text
{"time":"2026-08-23T08:18:39.938204+08:00","level":"INFO","msg":"session created","id":"closed-summary"}
--- FAIL: TestClosedSessionSummaryReportsClosedStatus (0.00s)
    regression_closed_summary_status_api_test.go:20: summary status="OPEN", want CLOSED
FAIL
FAIL	example.com/meteortrace/internal/api	1.183s
FAIL
```

## 期望行为

会话关闭成功后，摘要响应中的状态应为 `CLOSED`；未关闭会话的现有摘要行为应保持不变。
