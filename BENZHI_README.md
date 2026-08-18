# InventoryFlow 评测运行说明

## 项目用途

本项目是从零实现的仓储库存流转服务，面向仓库运营、盘点负责人和库存控制人员。服务接收商品与仓库主数据、入出库流水和实盘结果，持久化库存状态，按业务发生时间计算账面余额，并输出差异、调整和运营报表。

项目不是固定数据示例。HTTP API、CSV 输入、文件持久化、状态机、审批阈值、库存过账和 Web 页面连接同一套应用服务与仓储接口。服务重启后可以从 JSON 状态文件恢复业务数据。

## 主要模块

- `internal/domain` 定义业务实体、校验和状态转换。
- `internal/store` 提供事务式内存仓储、原子文件持久化和时点余额回放。
- `internal/service` 组织入出库、盘点、对账、审批和调整过账。
- `internal/importer` 校验并导入收货与盘点 CSV。
- `internal/report` 生成库存摘要、差异队列和审计事件。
- `internal/httpapi` 提供 JSON API 和实际可操作的 Web 控制台。

## 工具链

- `go.mod`：Go 1.23。
- 交付镜像：`golang:1.23.12-bookworm`。
- `GOTOOLCHAIN=local`。
- `CGO_ENABLED=0`。

## 本地运行

```bash
go run ./cmd/inventoryflow
```

默认地址为 `http://localhost:8080/`。状态文件默认为 `data/inventoryflow.json`，可设置 `INVENTORYFLOW_DATA` 指向其他受控路径。

## 完整验证

```bash
go test ./... -count=1
go vet ./...
go build ./...
```

专项问题复现命令和输入说明见 `BUG_REPRO.md`。双架构镜像使用 `build_benzhi_docker.sh linux/amd64` 与 `build_benzhi_docker.sh linux/arm64` 构建。镜像保留完整 Go 工具链，可在容器内重新执行测试、静态检查和构建。
