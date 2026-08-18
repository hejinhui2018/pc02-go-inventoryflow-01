package report

import (
	"context"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

func TestDashboardAggregatesPositions(t *testing.T) {
	repo := store.NewMemory()
	ctx := context.Background()
	now := time.Now().UTC()
	warehouse, _ := domain.NewWarehouse("SH", "Shanghai", "Asia/Shanghai", now)
	_ = repo.CreateWarehouse(ctx, warehouse)
	for i, quantity := range []int64{12, 5} {
		sku, _ := domain.NewSKU(string(rune('A'+i)), "Item", "each", "", now)
		_ = repo.CreateSKU(ctx, sku)
		movement, _ := domain.NewMovement(warehouse.ID, sku.ID, domain.MovementOpening, quantity, "OPEN"+sku.Code, "key"+sku.Code, "test", now, now)
		_, _, _ = repo.AppendMovement(ctx, movement, false)
	}
	dashboard, err := New(repo, func() time.Time { return now }).Dashboard(ctx, warehouse.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.SKUCount != 2 || dashboard.TotalUnits != 17 || len(dashboard.TopPositions) != 2 {
		t.Fatalf("dashboard=%+v", dashboard)
	}
}
