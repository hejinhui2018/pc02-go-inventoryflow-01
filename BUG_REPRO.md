# 盘点时点库存对账问题复现

## 业务现象

仓库允许在循环盘点期间继续处理收货和出库。盘点员在 10:05 完成某个 SKU 的实物计数，出库工位在 10:10 发走 7 件，盘点会话随后在 10:20 提交。出库属于盘点后的正常业务，不应成为盘点差异，也不应触发补偿调整。

含问题版本会把这笔盘点后出库计入账面预期，产生 7 件虚假盘盈。继续走调整过账会把正常出库补回库存，差异报表也会出现并不存在的异常。

## 专项命令

在仓库根目录执行：

```bash
go test ./internal/service -run '^TestReconcileCount(UsesLedgerBalanceAtPhysicalCountTime|IncludesMovementsBeforeEachPhysicalCount|DoesNotPostCompensatingStockForPostCountShipment)$' -count=1 -v
```

三个测试分别约束：

1. 盘点后出库不产生虚假差异或审批。
2. 盘点前已经发生的收货仍必须进入账面预期。
3. 调整过账与差异报表不能补回或展示盘点后正常出库。

## 稳定性

测试只使用固定 UTC 时间、内存仓储和确定性输入，不依赖网络、随机调度或外部服务。Bug baseline 应稳定失败，标准修复使用完全相同的专项命令应稳定通过。

## 不可回归行为

- 当前库存仍应包含盘点后发生的出库结果。
- 盘点前入库必须计入对应盘点行的账面数量。
- 不同仓库和 SKU 的流水保持隔离。
- 不修改测试、持久化格式、公开 API 或状态机定义。
