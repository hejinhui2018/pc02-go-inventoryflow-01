package domain

import (
	"testing"
	"time"
)

func TestCycleCountLifecycleAndLineReplacement(t *testing.T) {
	now := time.Date(2026, 8, 18, 1, 0, 0, 0, time.UTC)
	count, err := NewCycleCount(ID("wh-1"), "AUGUST-A", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := count.Start(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := count.RecordLine(ID("sku-1"), 10, now.Add(2*time.Minute), "li", "first"); err != nil {
		t.Fatal(err)
	}
	if err := count.RecordLine(ID("sku-1"), 11, now.Add(3*time.Minute), "li", "recount"); err != nil {
		t.Fatal(err)
	}
	if len(count.Lines) != 1 || count.Lines[0].ObservedQty != 11 {
		t.Fatalf("unexpected replacement: %+v", count.Lines)
	}
	if err := count.Submit(now.Add(4 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := count.MarkReconciled(now.Add(5 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if count.Status != CountReconciled {
		t.Fatalf("status=%s", count.Status)
	}
}

func TestPositionRejectsNegativeWithoutOverride(t *testing.T) {
	p := NewPosition(ID("wh-1"), ID("sku-1"))
	m, err := NewMovement(p.WarehouseID, p.SKUID, MovementShipment, -1, "SHIP-1", "k1", "tester", time.Now(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(m, false); err == nil {
		t.Fatal("expected insufficient stock")
	}
	if p.OnHand != 0 {
		t.Fatalf("position changed: %d", p.OnHand)
	}
}
