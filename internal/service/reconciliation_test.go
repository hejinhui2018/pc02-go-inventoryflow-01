package service

import (
	"context"
	"testing"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/report"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

type fixedClock struct{ at time.Time }

func (c *fixedClock) Now() time.Time { return c.at }

type reconcileFixture struct {
	app       *App
	repo      *store.Memory
	clock     *fixedClock
	warehouse domain.Warehouse
	sku       domain.SKU
	count     domain.CycleCount
}

func newReconcileFixture(t *testing.T, preCountReceipt int64) reconcileFixture {
	t.Helper()
	ctx := context.Background()
	clock := &fixedClock{at: time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC)}
	repo := store.NewMemory()
	app, err := New(repo, clock, Config{ApprovalThreshold: 1})
	if err != nil {
		t.Fatal(err)
	}
	warehouse, err := app.CreateWarehouse(ctx, CreateWarehouseInput{Code: "SHA", Name: "Shanghai DC", Timezone: "Asia/Shanghai"})
	if err != nil {
		t.Fatal(err)
	}
	sku, err := app.CreateSKU(ctx, CreateSKUInput{Code: "CABLE-1", Name: "USB-C Cable", Unit: "each", Category: "accessories"})
	if err != nil {
		t.Fatal(err)
	}
	clock.at = time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	if _, err := app.OpenBalance(ctx, warehouse.ID, sku.ID, 100, "OPEN-001", "system", clock.at); err != nil {
		t.Fatal(err)
	}
	if preCountReceipt > 0 {
		clock.at = time.Date(2026, 8, 18, 9, 30, 0, 0, time.UTC)
		if _, err := app.Receive(ctx, warehouse.ID, sku.ID, preCountReceipt, "RCV-100", "receipt-100", "receiver", clock.at); err != nil {
			t.Fatal(err)
		}
	}
	clock.at = time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	count, err := app.CreateCount(ctx, warehouse.ID, "COUNT-20260818-A")
	if err != nil {
		t.Fatal(err)
	}
	count, err = app.StartCount(ctx, count.ID)
	if err != nil {
		t.Fatal(err)
	}
	clock.at = time.Date(2026, 8, 18, 10, 5, 0, 0, time.UTC)
	count, err = app.RecordCount(ctx, RecordCountInput{CountID: count.ID, SKUID: sku.ID, ObservedQty: 100 + preCountReceipt, CountedAt: clock.at, Counter: "wang"})
	if err != nil {
		t.Fatal(err)
	}
	clock.at = time.Date(2026, 8, 18, 10, 10, 0, 0, time.UTC)
	if _, err := app.Ship(ctx, warehouse.ID, sku.ID, 7, "SHIP-900", "shipment-900", "picker", clock.at); err != nil {
		t.Fatal(err)
	}
	clock.at = time.Date(2026, 8, 18, 10, 20, 0, 0, time.UTC)
	count, err = app.SubmitCount(ctx, count.ID)
	if err != nil {
		t.Fatal(err)
	}
	return reconcileFixture{app: app, repo: repo, clock: clock, warehouse: warehouse, sku: sku, count: count}
}

func TestReconcileCountUsesLedgerBalanceAtPhysicalCountTime(t *testing.T) {
	fixture := newReconcileFixture(t, 0)
	reconciliation, approval, err := fixture.app.ReconcileCount(context.Background(), fixture.count.ID, "supervisor")
	if err != nil {
		t.Fatal(err)
	}
	if approval != nil {
		t.Fatalf("post-count shipment created approval: %+v", approval)
	}
	if len(reconciliation.Lines) != 0 || reconciliation.TotalAbsQty != 0 {
		t.Fatalf("false variance: %+v", reconciliation)
	}
}

func TestReconcileCountIncludesMovementsBeforeEachPhysicalCount(t *testing.T) {
	fixture := newReconcileFixture(t, 5)
	reconciliation, approval, err := fixture.app.ReconcileCount(context.Background(), fixture.count.ID, "supervisor")
	if err != nil {
		t.Fatal(err)
	}
	if approval != nil || len(reconciliation.Lines) != 0 {
		t.Fatalf("pre-count receipt not reflected: reconciliation=%+v approval=%+v", reconciliation, approval)
	}
}

func TestReconcileCountDoesNotPostCompensatingStockForPostCountShipment(t *testing.T) {
	fixture := newReconcileFixture(t, 0)
	ctx := context.Background()
	reconciliation, _, err := fixture.app.ReconcileCount(ctx, fixture.count.ID, "supervisor")
	if err != nil {
		t.Fatal(err)
	}
	adjustment, err := fixture.app.PostAdjustment(ctx, reconciliation.ID, "inventory-control")
	if err != nil {
		t.Fatal(err)
	}
	if len(adjustment.Lines) != 0 {
		t.Fatalf("unexpected adjustment lines: %+v", adjustment.Lines)
	}
	position, err := fixture.repo.GetPosition(ctx, fixture.warehouse.ID, fixture.sku.ID)
	if err != nil {
		t.Fatal(err)
	}
	if position.OnHand != 93 {
		t.Fatalf("post-count shipment was compensated, on_hand=%d", position.OnHand)
	}
	varianceReport, err := report.New(fixture.repo, fixture.clock.Now).Variances(ctx, fixture.warehouse.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(varianceReport.Rows) != 0 {
		t.Fatalf("report contains false variance: %+v", varianceReport.Rows)
	}
}
