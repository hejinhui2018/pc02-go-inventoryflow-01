package service

import (
	"context"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

func TestMovementIdempotencyReturnsOriginalWithoutDoublePosting(t *testing.T) {
	clock := &fixedClock{at: time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC)}
	repo := store.NewMemory()
	app, _ := New(repo, clock, Config{})
	ctx := context.Background()
	warehouse, _ := app.CreateWarehouse(ctx, CreateWarehouseInput{Code: "BJ", Name: "Beijing", Timezone: "Asia/Shanghai"})
	sku, _ := app.CreateSKU(ctx, CreateSKUInput{Code: "SKU-1", Name: "Item", Unit: "each"})
	first, err := app.Receive(ctx, warehouse.ID, sku.ID, 10, "RCV-1", "same-key", "tester", clock.at)
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Receive(ctx, warehouse.ID, sku.ID, 10, "RCV-1", "same-key", "tester", clock.at)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Duplicate || first.Movement.ID != second.Movement.ID || second.Position.OnHand != 10 {
		t.Fatalf("unexpected idempotency result: first=%+v second=%+v", first, second)
	}
}
