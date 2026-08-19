# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。在当前 arm64 平台构建复现镜像：

```bash
docker build -f benzhi.Dockerfile -t go-calibration-hub__004-bug:20260819 .
```

## 环境构建与编译

镜像构建和容器内 `go build ./...` 均成功，故障出现在采样质量和复核判断阶段。

## 故障触发步骤

在项目目录执行：

```bash
go test -count=1 -run TestAcceptedReviewRejectsNegativeOutOfToleranceReadings ./internal/review
```

测试提交两个低于目标且超过设备容差的读数，再请求接受复核。

## 实际错误输出

```text
--- FAIL: TestAcceptedReviewRejectsNegativeOutOfToleranceReadings (0.00s)
    service_test.go:29: accepted review succeeded for negative deviations beyond tolerance
FAIL
FAIL	calibration-hub/internal/review	0.001s
FAIL
```

## 期望行为

超出容差的负向读数应被质量页面和复核流程识别为异常，接受复核不能直接通过。
