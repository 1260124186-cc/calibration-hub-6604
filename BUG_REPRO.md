# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。在当前 arm64 平台构建复现镜像：

```bash
docker build -f benzhi.Dockerfile -t go-calibration-hub__003-bug:20260819 .
```

## 环境构建与编译

镜像构建完成后，在容器内执行 `go build ./...` 可以成功，说明故障不在编译阶段。

## 故障触发步骤

在项目目录运行：

```bash
go test -count=1 -run TestResampleStartsFreshObservationCycleAndAllowsFinalReview ./internal/review
```

该测试先录入一轮包含超容差读数的采样，提交“需要复采样”的复核，再按相同步骤录入替换读数。

## 实际错误输出

```text
--- FAIL: TestResampleStartsFreshObservationCycleAndAllowsFinalReview (0.00s)
    service_test.go:33: record fresh-cycle observation: an observation already exists for this step
FAIL
FAIL	calibration-hub/internal/review	0.001s
FAIL
```

## 期望行为

复采样应开启新的观测周期，技术员可以录入每个步骤的替换读数；所有替换读数满足容差后，质量人员可以提交最终接受复核。
