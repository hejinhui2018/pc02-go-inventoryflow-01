package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type CountStatus string

const (
	CountDraft      CountStatus = "DRAFT"
	CountCounting   CountStatus = "COUNTING"
	CountSubmitted  CountStatus = "SUBMITTED"
	CountReconciled CountStatus = "RECONCILED"
	CountCancelled  CountStatus = "CANCELLED"
)

type CountLine struct {
	ID          ID        `json:"id"`
	SKUID       ID        `json:"sku_id"`
	ObservedQty int64     `json:"observed_qty"`
	CountedAt   time.Time `json:"counted_at"`
	Counter     string    `json:"counter"`
	Note        string    `json:"note"`
}

type CycleCount struct {
	ID          ID          `json:"id"`
	WarehouseID ID          `json:"warehouse_id"`
	Reference   string      `json:"reference"`
	Status      CountStatus `json:"status"`
	Lines       []CountLine `json:"lines"`
	CreatedAt   time.Time   `json:"created_at"`
	StartedAt   *time.Time  `json:"started_at,omitempty"`
	SubmittedAt *time.Time  `json:"submitted_at,omitempty"`
	ClosedAt    *time.Time  `json:"closed_at,omitempty"`
	Version     int64       `json:"version"`
}

func NewCycleCount(warehouseID ID, reference string, now time.Time) (CycleCount, error) {
	reference = strings.TrimSpace(reference)
	if warehouseID.Empty() || reference == "" {
		return CycleCount{}, fmt.Errorf("%w: count warehouse and reference required", ErrInvalidArgument)
	}
	return CycleCount{ID: NewID("count"), WarehouseID: warehouseID, Reference: reference, Status: CountDraft, Lines: []CountLine{}, CreatedAt: now.UTC(), Version: 1}, nil
}

func (c *CycleCount) Start(now time.Time) error {
	if c.Status != CountDraft {
		return fmt.Errorf("%w: count cannot start from %s", ErrInvalidState, c.Status)
	}
	at := now.UTC()
	c.Status, c.StartedAt = CountCounting, &at
	c.Version++
	return nil
}

func (c *CycleCount) RecordLine(skuID ID, observed int64, countedAt time.Time, counter, note string) error {
	if c.Status != CountCounting || skuID.Empty() || observed < 0 || countedAt.IsZero() || strings.TrimSpace(counter) == "" {
		return fmt.Errorf("%w: invalid count line", ErrInvalidArgument)
	}
	if c.StartedAt != nil && countedAt.Before(c.StartedAt.Add(-5*time.Minute)) {
		return fmt.Errorf("%w: line predates count window", ErrInvalidArgument)
	}
	for i := range c.Lines {
		if c.Lines[i].SKUID == skuID {
			c.Lines[i].ObservedQty, c.Lines[i].CountedAt, c.Lines[i].Counter, c.Lines[i].Note = observed, countedAt.UTC(), strings.TrimSpace(counter), strings.TrimSpace(note)
			c.Version++
			return nil
		}
	}
	c.Lines = append(c.Lines, CountLine{ID: NewID("line"), SKUID: skuID, ObservedQty: observed, CountedAt: countedAt.UTC(), Counter: strings.TrimSpace(counter), Note: strings.TrimSpace(note)})
	sort.Slice(c.Lines, func(i, j int) bool { return c.Lines[i].SKUID < c.Lines[j].SKUID })
	c.Version++
	return nil
}

func (c *CycleCount) Submit(now time.Time) error {
	if c.Status != CountCounting || len(c.Lines) == 0 {
		return fmt.Errorf("%w: count must contain lines before submit", ErrInvalidState)
	}
	at := now.UTC()
	c.Status, c.SubmittedAt = CountSubmitted, &at
	c.Version++
	return nil
}

func (c *CycleCount) MarkReconciled(now time.Time) error {
	if c.Status != CountSubmitted {
		return fmt.Errorf("%w: only submitted count can reconcile", ErrInvalidState)
	}
	at := now.UTC()
	c.Status, c.ClosedAt = CountReconciled, &at
	c.Version++
	return nil
}

func (c *CycleCount) Cancel(now time.Time) error {
	if c.Status == CountReconciled || c.Status == CountCancelled {
		return fmt.Errorf("%w: count already closed", ErrInvalidState)
	}
	at := now.UTC()
	c.Status, c.ClosedAt = CountCancelled, &at
	c.Version++
	return nil
}
