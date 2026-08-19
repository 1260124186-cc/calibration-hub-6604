# 修复前故障复现（Docker）

## 项目与标准命令
项目为 calibration-hub，标准构建命令为 `go build ./...`，定向复现命令为 `go test -count=1 -run TestFilterByStageAcceptsCaseInsensitiveStageNames ./internal/report`。

## 环境构建与编译
在当前 arm64 Docker 平台构建 bug 镜像成功，容器内 `go build ./...` 通过。

## 故障触发步骤
使用 `READY_FOR_REVIEW` 作为阶段筛选值调用计划列表筛选。

## 实际错误输出
`--- FAIL: TestFilterByStageAcceptsCaseInsensitiveStageNames (0.00s)`
`filters_test.go:12: expected case-insensitive ready_for_review filter, got []domain.CalibrationPlan{}`

## 期望行为
阶段筛选值大小写不同但语义相同，仍应返回对应计划。
