package report

import (
	"context"
	"sort"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

type AuditEvent struct {
	At        time.Time `json:"at"`
	Type      string    `json:"type"`
	EntityID  domain.ID `json:"entity_id"`
	Summary   string    `json:"summary"`
	Reference string    `json:"reference"`
}

func (b *Builder) AuditTrail(ctx context.Context, warehouseID domain.ID, limit int) ([]AuditEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	state, err := b.repo.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	result := []AuditEvent{}
	for _, movement := range state.Movements {
		if movement.WarehouseID == warehouseID {
			result = append(result, AuditEvent{At: movement.RecordedAt, Type: "MOVEMENT_" + string(movement.Kind), EntityID: movement.ID, Summary: movement.Actor, Reference: movement.Reference})
		}
	}
	for _, count := range state.Counts {
		if count.WarehouseID == warehouseID {
			result = append(result, AuditEvent{At: count.CreatedAt, Type: "COUNT_" + string(count.Status), EntityID: count.ID, Summary: count.Reference, Reference: count.Reference})
		}
	}
	for _, reconciliation := range state.Reconciliations {
		if reconciliation.WarehouseID == warehouseID {
			result = append(result, AuditEvent{At: reconciliation.CreatedAt, Type: "RECONCILIATION_" + string(reconciliation.Status), EntityID: reconciliation.ID, Summary: reconciliation.CountID.String(), Reference: reconciliation.CountID.String()})
		}
	}
	for _, adjustment := range state.Adjustments {
		if adjustment.WarehouseID == warehouseID {
			result = append(result, AuditEvent{At: adjustment.CreatedAt, Type: "ADJUSTMENT_" + string(adjustment.Status), EntityID: adjustment.ID, Summary: adjustment.ReconciliationID.String(), Reference: adjustment.ReconciliationID.String()})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].At.After(result[j].At) })
	if len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}
