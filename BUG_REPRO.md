# 修复前故障复现（Docker）

## 项目与标准命令
项目为 calibration-hub，标准构建命令为 `go build ./...`，定向复现命令为 `go test -count=1 -run TestSubmitDoesNotLeaveReviewWhenPlanTransitionFails ./internal/review`。

## 环境构建与编译
在当前 arm64 Docker 平台构建 bug 镜像成功，容器内 `go build ./...` 通过。

## 故障触发步骤
让复核状态切换在复核记录保存成功后返回一次存储错误，再查询同一计划的复核记录。

## 实际错误输出
`--- FAIL: TestSubmitDoesNotLeaveReviewWhenPlanTransitionFails (0.00s)`
`service_test.go:48: review should not remain after failed transition`

## 期望行为
状态切换失败时不应留下复核记录，修复存储或状态后可以安全重试。
