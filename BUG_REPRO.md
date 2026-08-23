# Bug 复现说明

## 项目与标准命令

Meteor Trace 是一个面向天文观测站的本地 HTTP 服务，用于接收观测会话与遥测包、维护会话生命周期并生成观测摘要。

标准构建命令：

```bash
go build ./...
```

## 环境构建与编译

在 Go 1.26.2 环境中执行：

```bash
go build ./...
```

命令成功完成，无编译错误。

## 故障触发步骤

在初始代码上执行定向复现命令：

```bash
go test -count=1 -run TestAcceptedTelemetryPayloadSurvivesClose ./internal/api
```

该场景创建观测会话，提交带有非空 payload 的遥测包，关闭会话后读取关闭响应，检查原始 payload 是否仍然存在。

## 实际错误输出

```text
--- FAIL: TestAcceptedTelemetryPayloadSurvivesClose (0.00s)
    regression_payload_api_test.go:46: payload was not preserved: {"ID":"payload-session","Station":"alpha","Target":"M42","StartedAt":"2026-01-01T00:00:00Z","ClosedAt":"2026-01-01T00:00:00Z","Status":"CLOSED","Packets":[{"sequence":1,"sampled_at":"2026-01-01T00:00:01Z","temperature_c":3,"signal":0.8,"payload":""}]}
FAIL
FAIL	example.com/meteortrace/internal/api	1.600s
FAIL
```

## 期望行为

遥测包被接受后，payload 应在会话关闭及导出记录中保持提交时的原始内容，不应被清空；其他正常的会话、遥测接收和关闭行为应保持不变。
