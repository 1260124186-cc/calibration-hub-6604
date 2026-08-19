# 修复前故障复现（Docker）

## 项目与标准命令
项目为 calibration-hub，标准构建命令为 `go build ./...`，定向复现命令为 `go test -count=1 -run TestAcceptedOutlierStillNeedsAttention ./internal/report`。

## 环境构建与编译
在当前 arm64 Docker 平台构建 bug 镜像成功，容器内 `go build ./...` 通过。

## 故障触发步骤
构造一个已接受计划，将质量摘要中的最大偏差设置为 0.8，而设备容差为 0.25，然后执行定向测试。

## 实际错误输出
`--- FAIL: TestAcceptedOutlierStillNeedsAttention (0.00s)`
`details_test.go:13: accepted plan with an outlier should need attention`

## 期望行为
已接受计划出现超容差读数时仍应标记需要关注，并进入后续趋势和风险处理。
