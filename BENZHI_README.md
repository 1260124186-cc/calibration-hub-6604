# calibration-hub__006 Docker 交付说明

## 项目概览
- Calibration Hub 为实验室传感器提供校准计划、步骤观测和质量复核 API。实验技术员创建计划并采集读数，质量负责人根据设备容差完成复核，实验主管可以查看各实验区的阶段汇总。
- Go module: `calibration-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh calibration-hub__006-benzhi linux/amd64
docker run --rm -it calibration-hub__006-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `10`, `12`, `18`, `20`, `8080`
