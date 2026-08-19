# 修复前故障复现（Docker）

## 项目与标准命令
项目为 calibration-hub，标准构建命令为 `go build ./...`，定向复现命令为 `go test -count=1 -run TestDecodeJSONRejectsTrailingJSON ./internal/api`。

## 环境构建与编译
在当前 arm64 Docker 平台构建 bug 镜像成功，容器内 `go build ./...` 通过。

## 故障触发步骤
在 API 请求体中发送一个合法计划 JSON，后面追加第二个 JSON 对象，然后执行定向测试。

## 实际错误输出
`--- FAIL: TestDecodeJSONRejectsTrailingJSON (0.00s)`
`json_test.go:16: expected trailing JSON to be rejected`

## 期望行为
请求体包含额外 JSON 或非空尾随内容时应返回请求错误，单个合法 JSON 仍可正常处理。
