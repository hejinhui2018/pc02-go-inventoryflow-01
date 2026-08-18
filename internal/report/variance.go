package report

import (
	"context"
	"sort"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

type VarianceRow struct {
	ReconciliationID domain.ID                   `json:"reconciliation_id"`
	CountID          domain.ID                   `json:"count_id"`
	SKUID            domain.ID                   `json:"sku_id"`
	SKUCode          string                      `json:"sku_code"`
	CountedAt        time.Time                   `json:"counted_at"`
	ExpectedQty      int64                       `json:"expected_qty"`
	ObservedQty      int64                       `json:"observed_qty"`
	VarianceQty      int64                       `json:"variance_qty"`
	Status           domain.ReconciliationStatus `json:"status"`
}

type VarianceReport struct {
	WarehouseID      domain.ID     `json:"warehouse_id"`
	GeneratedAt      time.Time     `json:"generated_at"`
	Rows             []VarianceRow `json:"rows"`
	AbsoluteVariance int64         `json:"absolute_variance"`
}

func (b *Builder) Variances(ctx context.Context, warehouseID domain.ID, includePosted bool) (VarianceReport, error) {
	items, err := b.repo.ListReconciliations(ctx, warehouseID)
	if err != nil {
		return VarianceReport{}, err
	}
	report := VarianceReport{WarehouseID: warehouseID, GeneratedAt: b.now().UTC(), Rows: []VarianceRow{}}
	for _, item := range items {
		if !includePosted && item.Status == domain.ReconciliationPosted {
			continue
		}
		for _, line := range item.Lines {
			sku, err := b.repo.GetSKU(ctx, line.SKUID)
			if err != nil {
				return VarianceReport{}, err
			}
			report.Rows = append(report.Rows, VarianceRow{ReconciliationID: item.ID, CountID: item.CountID, SKUID: line.SKUID, SKUCode: sku.Code, CountedAt: line.CountedAt, ExpectedQty: line.ExpectedQty, ObservedQty: line.ObservedQty, VarianceQty: line.VarianceQty, Status: item.Status})
			value := line.VarianceQty
			if value < 0 {
				value = -value
			}
			report.AbsoluteVariance += value
		}
	}
	sort.Slice(report.Rows, func(i, j int) bool {
		if report.Rows[i].CountedAt.Equal(report.Rows[j].CountedAt) {
			return report.Rows[i].SKUCode < report.Rows[j].SKUCode
		}
		return report.Rows[i].CountedAt.After(report.Rows[j].CountedAt)
	})
	return report, nil
}

func ReconciliationHasVariance(repo store.Repository, ctx context.Context, id domain.ID) (bool, error) {
	item, err := repo.GetReconciliation(ctx, id)
	if err != nil {
		return false, err
	}
	return len(item.Lines) > 0 && item.TotalAbsQty > 0, nil
}
