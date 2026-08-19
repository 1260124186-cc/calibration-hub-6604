# 修复前故障复现（Docker）

## 项目与标准命令
项目为 calibration-hub，标准构建命令为 `go build ./...`，定向复现命令为 `go test -count=1 -run TestTimelineKeepsSamplingCompletionForAcceptedPlan ./internal/calibration`。

## 环境构建与编译
在当前 arm64 Docker 平台构建 bug 镜像成功，容器内 `go build ./...` 通过。

## 故障触发步骤
构造一个 stage 为 accepted 的已完成计划并生成时间线，检查事件类型列表。

## 实际错误输出
`--- FAIL: TestTimelineKeepsSamplingCompletionForAcceptedPlan (0.00s)`
`timeline_test.go:18: accepted plan timeline should include sampling_completed`

## 期望行为
已接受或已退回的终态计划时间线应保留采样完成事件，便于审阅完整流程。
