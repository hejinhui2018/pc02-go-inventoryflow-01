package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func seedCatalog(t *testing.T, repo *Memory) (domain.Warehouse, domain.SKU) {
	t.Helper()
	now := time.Date(2026, 8, 18, 1, 0, 0, 0, time.UTC)
	warehouse, err := domain.NewWarehouse("SHA", "Shanghai", "Asia/Shanghai", now)
	if err != nil {
		t.Fatal(err)
	}
	sku, err := domain.NewSKU("A-1", "Adapter", "each", "parts", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateWarehouse(context.Background(), warehouse); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateSKU(context.Background(), sku); err != nil {
		t.Fatal(err)
	}
	return warehouse, sku
}

func TestBalanceAtOrdersByBusinessTimeNotRecordingTime(t *testing.T) {
	repo := NewMemory()
	warehouse, sku := seedCatalog(t, repo)
	ctx := context.Background()
	base := time.Date(2026, 8, 18, 2, 0, 0, 0, time.UTC)
	m1, _ := domain.NewMovement(warehouse.ID, sku.ID, domain.MovementOpening, 100, "OPEN", "open", "tester", base, base)
	m2, _ := domain.NewMovement(warehouse.ID, sku.ID, domain.MovementShipment, -8, "SHIP", "ship", "tester", base.Add(2*time.Hour), base.Add(4*time.Hour))
	m3, _ := domain.NewMovement(warehouse.ID, sku.ID, domain.MovementReceipt, 3, "REC", "rec", "tester", base.Add(time.Hour), base.Add(5*time.Hour))
	for _, movement := range []domain.Movement{m1, m2, m3} {
		if _, _, err := repo.AppendMovement(ctx, movement, false); err != nil {
			t.Fatal(err)
		}
	}
	point, err := repo.BalanceAt(ctx, warehouse.ID, sku.ID, base.Add(90*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if point.Quantity != 103 || point.Movements != 2 {
		t.Fatalf("point=%+v", point)
	}
	position, _ := repo.GetPosition(ctx, warehouse.ID, sku.ID)
	if position.OnHand != 95 {
		t.Fatalf("current=%d", position.OnHand)
	}
}

func TestFileRepositoryPersistsAtomicState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	repo, err := NewFile(path)
	if err != nil {
		t.Fatal(err)
	}
	warehouse, sku := seedCatalog(t, repo)
	now := time.Now().UTC()
	movement, _ := domain.NewMovement(warehouse.ID, sku.ID, domain.MovementOpening, 15, "OPEN", "open", "tester", now, now)
	if _, _, err := repo.AppendMovement(context.Background(), movement, false); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewFile(path)
	if err != nil {
		t.Fatal(err)
	}
	position, err := reloaded.GetPosition(context.Background(), warehouse.ID, sku.ID)
	if err != nil {
		t.Fatal(err)
	}
	if position.OnHand != 15 {
		t.Fatalf("on_hand=%d", position.OnHand)
	}
}
