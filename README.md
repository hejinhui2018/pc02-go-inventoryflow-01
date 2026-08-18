# InventoryFlow 仓储库存流转系统

InventoryFlow 是面向多仓运营团队的库存台账与循环盘点服务。它接收收货、出库、调拨和库存调整事件，将事件持久化为可按业务发生时间回放的库存流水，并通过盘点、差异审批、调整过账和报表形成闭环。

系统解决的核心问题不是简单的库存加减，而是仓库持续作业期间的状态一致性：盘点员记录某个 SKU 的实物数量后，其他工位仍可能继续收货或出库。对账必须使用每条盘点记录的实际计数时点，不能把盘点后的业务流水误判为盘点差异。

## 业务链

1. Web/API 或 CSV 导入收货、出库和实盘数量。
2. 持久化仓储流水并维护当前库存位置，同时支持任意时间点的账面余额查询。
3. 盘点会话经历草稿、计数、提交和已对账状态；每个 SKU 保留独立计数时间。
4. 对账服务产生差异行，大额差异进入审批，小额差异自动批准。
5. 已批准差异生成调整流水并过账，仪表盘、差异报表和审计时间线随之更新。

## 目录

- `cmd/inventoryflow`：HTTP 服务入口和优雅停机。
- `internal/domain`：SKU、仓库、流水、盘点、差异、审批和调整状态机。
- `internal/store`：内存事务、JSON 文件持久化、时点余额与查询。
- `internal/service`：入出库、盘点、对账、审批和调整应用服务。
- `internal/importer`：收货单与盘点结果 CSV 导入。
- `internal/report`：运营仪表盘、差异报表和审计时间线。
- `internal/httpapi`：JSON API 与内嵌 Web 控制台。

## 启动

```bash
go run ./cmd/inventoryflow
```

默认监听 `:8080`，状态持久化到 `data/inventoryflow.json`。可通过 `INVENTORYFLOW_ADDR`、`INVENTORYFLOW_DATA`、`INVENTORYFLOW_APPROVAL_THRESHOLD` 和 `INVENTORYFLOW_ALLOW_NEGATIVE` 调整运行参数。

打开 `http://localhost:8080/` 可访问库存控制台，`GET /api/health` 用于健康检查。

## 验证

```bash
go test ./... -count=1
go vet ./...
go build ./...
```
