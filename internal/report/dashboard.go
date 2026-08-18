package report

import (
	"context"
	"sort"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

type Dashboard struct {
	GeneratedAt         time.Time         `json:"generated_at"`
	WarehouseID         domain.ID         `json:"warehouse_id"`
	SKUCount            int               `json:"sku_count"`
	TotalUnits          int64             `json:"total_units"`
	NegativePositions   int               `json:"negative_positions"`
	OpenCounts          int               `json:"open_counts"`
	OpenReconciliations int               `json:"open_reconciliations"`
	PendingAdjustments  int               `json:"pending_adjustments"`
	TopPositions        []PositionSummary `json:"top_positions"`
}

type PositionSummary struct {
	SKUID    domain.ID `json:"sku_id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Quantity int64     `json:"quantity"`
}

type Builder struct {
	repo store.Repository
	now  func() time.Time
}

func New(repo store.Repository, now func() time.Time) *Builder {
	if now == nil {
		now = time.Now
	}
	return &Builder{repo: repo, now: now}
}

func (b *Builder) Dashboard(ctx context.Context, warehouseID domain.ID) (Dashboard, error) {
	positions, err := b.repo.ListPositions(ctx, warehouseID)
	if err != nil {
		return Dashboard{}, err
	}
	counts, err := b.repo.ListCounts(ctx, warehouseID)
	if err != nil {
		return Dashboard{}, err
	}
	reconciliations, err := b.repo.ListReconciliations(ctx, warehouseID)
	if err != nil {
		return Dashboard{}, err
	}
	adjustments, err := b.repo.ListAdjustments(ctx, warehouseID)
	if err != nil {
		return Dashboard{}, err
	}
	result := Dashboard{GeneratedAt: b.now().UTC(), WarehouseID: warehouseID, SKUCount: len(positions), TopPositions: []PositionSummary{}}
	for _, position := range positions {
		result.TotalUnits += position.OnHand
		if position.OnHand < 0 {
			result.NegativePositions++
		}
		sku, err := b.repo.GetSKU(ctx, position.SKUID)
		if err != nil {
			return Dashboard{}, err
		}
		result.TopPositions = append(result.TopPositions, PositionSummary{SKUID: sku.ID, Code: sku.Code, Name: sku.Name, Quantity: position.OnHand})
	}
	for _, count := range counts {
		if count.Status != domain.CountReconciled && count.Status != domain.CountCancelled {
			result.OpenCounts++
		}
	}
	for _, item := range reconciliations {
		if item.Status == domain.ReconciliationOpen || item.Status == domain.ReconciliationApproved {
			result.OpenReconciliations++
		}
	}
	for _, item := range adjustments {
		if item.Status == domain.AdjustmentPending {
			result.PendingAdjustments++
		}
	}
	sort.Slice(result.TopPositions, func(i, j int) bool {
		ai, aj := result.TopPositions[i].Quantity, result.TopPositions[j].Quantity
		if ai < 0 {
			ai = -ai
		}
		if aj < 0 {
			aj = -aj
		}
		if ai == aj {
			return result.TopPositions[i].Code < result.TopPositions[j].Code
		}
		return ai > aj
	})
	if len(result.TopPositions) > 8 {
		result.TopPositions = result.TopPositions[:8]
	}
	return result, nil
}
