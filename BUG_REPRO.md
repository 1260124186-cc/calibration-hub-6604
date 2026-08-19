# 修复前故障复现（Docker）

## 项目与标准命令

Calibration Hub 使用 Go 服务入口 `go run ./cmd/server`。本机为 arm64 平台，镜像构建后使用同一套 Go 工具链执行编译和测试。

## 环境构建与编译

使用项目提供的 `build_benzhi_docker.sh` 构建镜像后，容器内执行 `go build ./...` 可以通过，说明服务代码可以正常编译启动。

## 故障触发步骤

在容器内进入项目目录，执行：

```text
go test -count=1 -run TestSubmitRejectsAcceptedDecisionWhenAnyStepExceedsDeviceTolerance ./internal/review
```

## 实际错误输出

```text
--- FAIL: TestSubmitRejectsAcceptedDecisionWhenAnyStepExceedsDeviceTolerance (0.00s)
    service_test.go:29: accepted decision must be rejected when one step is outside device tolerance
FAIL
FAIL	calibration-hub/internal/review
FAIL
```

## 期望行为

当任一已采样步骤的偏差超过设备容差时，质量复核不能将该校准计划标记为接受。
