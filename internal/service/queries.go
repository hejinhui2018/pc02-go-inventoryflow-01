package service

import (
	"context"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

type InventoryView struct {
	Position  domain.Position  `json:"position"`
	SKU       domain.SKU       `json:"sku"`
	Warehouse domain.Warehouse `json:"warehouse"`
}

func (a *App) Inventory(ctx context.Context, warehouseID domain.ID) ([]InventoryView, error) {
	positions, err := a.repo.ListPositions(ctx, warehouseID)
	if err != nil {
		return nil, err
	}
	result := make([]InventoryView, 0, len(positions))
	for _, position := range positions {
		sku, err := a.repo.GetSKU(ctx, position.SKUID)
		if err != nil {
			return nil, err
		}
		warehouse, err := a.repo.GetWarehouse(ctx, position.WarehouseID)
		if err != nil {
			return nil, err
		}
		result = append(result, InventoryView{Position: position, SKU: sku, Warehouse: warehouse})
	}
	return result, nil
}

type LedgerView struct {
	Movements []domain.Movement `json:"movements"`
	Opening   int64             `json:"opening"`
	Closing   int64             `json:"closing"`
	From      time.Time         `json:"from"`
	To        time.Time         `json:"to"`
}

func (a *App) Ledger(ctx context.Context, warehouseID, skuID domain.ID, from, to time.Time) (LedgerView, error) {
	movements, err := a.repo.ListMovements(ctx, warehouseID, skuID, from, to)
	if err != nil {
		return LedgerView{}, err
	}
	openingAt := from.Add(-time.Nanosecond)
	opening, err := a.repo.BalanceAt(ctx, warehouseID, skuID, openingAt)
	if err != nil {
		return LedgerView{}, err
	}
	view := LedgerView{Movements: movements, Opening: opening.Quantity, Closing: opening.Quantity, From: from, To: to}
	for _, movement := range movements {
		view.Closing += movement.QuantityDelta
	}
	return view, nil
}
