# Calibration Hub

Calibration Hub 为实验室传感器提供校准计划、步骤观测和质量复核 API。实验技术员创建计划并采集读数，质量负责人根据设备容差完成复核，实验主管可以查看各实验区的阶段汇总。

## 运行

```bash
go run ./cmd/server -addr 127.0.0.1:8080
go test ./...
go build ./...
```

默认内存中载入 `sensor-alpha`、`sensor-beta` 和 `sensor-gamma` 三台设备。服务无需环境变量或外部依赖。

## 目录

- `cmd/server`：HTTP 服务入口。
- `internal/api`：路由、请求解析与 JSON 响应。
- `internal/calibration`：计划生命周期、步骤和设备规则。
- `internal/observation`：读数验证与偏差计算。
- `internal/review`：质量结论和复核约束。
- `internal/report`：区域及阶段汇总。
- `internal/store`：并发安全的内存持久层。

## API

- `GET /healthz`
- `GET /api/devices`
- `POST /api/plans`
- `GET /api/plans/{id}`
- `POST /api/plans/{id}/observations`
- `POST /api/plans/{id}/reviews`
- `GET /api/summary`
