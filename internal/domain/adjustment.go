package domain

import (
	"fmt"
	"time"
)

type AdjustmentStatus string

const (
	AdjustmentPending AdjustmentStatus = "PENDING"
	AdjustmentPosted  AdjustmentStatus = "POSTED"
	AdjustmentFailed  AdjustmentStatus = "FAILED"
)

type AdjustmentLine struct {
	SKUID    ID     `json:"sku_id"`
	Quantity int64  `json:"quantity"`
	Reason   string `json:"reason"`
}

type Adjustment struct {
	ID               ID               `json:"id"`
	ReconciliationID ID               `json:"reconciliation_id"`
	WarehouseID      ID               `json:"warehouse_id"`
	Lines            []AdjustmentLine `json:"lines"`
	Status           AdjustmentStatus `json:"status"`
	CreatedAt        time.Time        `json:"created_at"`
	PostedAt         *time.Time       `json:"posted_at,omitempty"`
	Failure          string           `json:"failure,omitempty"`
	Version          int64            `json:"version"`
}

func NewAdjustment(r Reconciliation, now time.Time) (Adjustment, error) {
	if r.Status != ReconciliationApproved && !(r.Status == ReconciliationOpen && r.TotalAbsQty == 0) {
		return Adjustment{}, fmt.Errorf("%w: reconciliation not ready for adjustment", ErrInvalidState)
	}
	a := Adjustment{ID: NewID("adjustment"), ReconciliationID: r.ID, WarehouseID: r.WarehouseID, Status: AdjustmentPending, CreatedAt: now.UTC(), Lines: []AdjustmentLine{}, Version: 1}
	for _, variance := range r.Lines {
		a.Lines = append(a.Lines, AdjustmentLine{SKUID: variance.SKUID, Quantity: variance.VarianceQty, Reason: variance.Reason})
	}
	return a, nil
}

func (a *Adjustment) MarkPosted(now time.Time) error {
	if a.Status != AdjustmentPending {
		return fmt.Errorf("%w: adjustment not pending", ErrInvalidState)
	}
	at := now.UTC()
	a.Status, a.PostedAt = AdjustmentPosted, &at
	a.Version++
	return nil
}

func (a *Adjustment) MarkFailed(message string) error {
	if a.Status != AdjustmentPending || message == "" {
		return fmt.Errorf("%w: adjustment failure state invalid", ErrInvalidState)
	}
	a.Status, a.Failure = AdjustmentFailed, message
	a.Version++
	return nil
}
