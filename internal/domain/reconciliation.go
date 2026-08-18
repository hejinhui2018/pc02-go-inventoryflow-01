package domain

import (
	"fmt"
	"time"
)

type ReconciliationStatus string

const (
	ReconciliationOpen     ReconciliationStatus = "OPEN"
	ReconciliationApproved ReconciliationStatus = "APPROVED"
	ReconciliationPosted   ReconciliationStatus = "POSTED"
	ReconciliationRejected ReconciliationStatus = "REJECTED"
)

type VarianceLine struct {
	ID          ID        `json:"id"`
	CountLineID ID        `json:"count_line_id"`
	SKUID       ID        `json:"sku_id"`
	CountedAt   time.Time `json:"counted_at"`
	ExpectedQty int64     `json:"expected_qty"`
	ObservedQty int64     `json:"observed_qty"`
	VarianceQty int64     `json:"variance_qty"`
	Reason      string    `json:"reason"`
}

type Reconciliation struct {
	ID          ID                   `json:"id"`
	CountID     ID                   `json:"count_id"`
	WarehouseID ID                   `json:"warehouse_id"`
	Status      ReconciliationStatus `json:"status"`
	Lines       []VarianceLine       `json:"lines"`
	TotalAbsQty int64                `json:"total_abs_qty"`
	CreatedAt   time.Time            `json:"created_at"`
	ApprovedAt  *time.Time           `json:"approved_at,omitempty"`
	PostedAt    *time.Time           `json:"posted_at,omitempty"`
	Version     int64                `json:"version"`
}

func NewReconciliation(count CycleCount, expected map[ID]int64, now time.Time) (Reconciliation, error) {
	if count.Status != CountSubmitted {
		return Reconciliation{}, fmt.Errorf("%w: count must be submitted", ErrInvalidState)
	}
	r := Reconciliation{ID: NewID("recon"), CountID: count.ID, WarehouseID: count.WarehouseID, Status: ReconciliationOpen, Lines: []VarianceLine{}, CreatedAt: now.UTC(), Version: 1}
	for _, line := range count.Lines {
		want, ok := expected[line.ID]
		if !ok {
			return Reconciliation{}, fmt.Errorf("%w: missing expected balance for line %s", ErrInvalidArgument, line.ID)
		}
		delta := line.ObservedQty - want
		if delta == 0 {
			continue
		}
		abs := delta
		if abs < 0 {
			abs = -abs
		}
		r.TotalAbsQty += abs
		r.Lines = append(r.Lines, VarianceLine{ID: NewID("variance"), CountLineID: line.ID, SKUID: line.SKUID, CountedAt: line.CountedAt, ExpectedQty: want, ObservedQty: line.ObservedQty, VarianceQty: delta, Reason: "PHYSICAL_COUNT"})
	}
	return r, nil
}

func (r Reconciliation) RequiresApproval(threshold int64) bool {
	return r.TotalAbsQty > threshold
}

func (r *Reconciliation) Approve(now time.Time) error {
	if r.Status != ReconciliationOpen {
		return fmt.Errorf("%w: reconciliation cannot approve from %s", ErrInvalidState, r.Status)
	}
	at := now.UTC()
	r.Status, r.ApprovedAt = ReconciliationApproved, &at
	r.Version++
	return nil
}

func (r *Reconciliation) Reject(now time.Time) error {
	if r.Status != ReconciliationOpen {
		return fmt.Errorf("%w: reconciliation cannot reject", ErrInvalidState)
	}
	r.Status = ReconciliationRejected
	r.Version++
	return nil
}

func (r *Reconciliation) MarkPosted(now time.Time) error {
	if r.Status != ReconciliationApproved && !(r.Status == ReconciliationOpen && r.TotalAbsQty == 0) {
		return fmt.Errorf("%w: reconciliation not approved", ErrInvalidState)
	}
	at := now.UTC()
	r.Status, r.PostedAt = ReconciliationPosted, &at
	r.Version++
	return nil
}
