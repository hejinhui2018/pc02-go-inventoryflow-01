package service

import (
	"context"
	"fmt"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (a *App) PostAdjustment(ctx context.Context, reconciliationID domain.ID, actor string) (domain.Adjustment, error) {
	reconciliation, err := a.repo.GetReconciliation(ctx, reconciliationID)
	if err != nil {
		return domain.Adjustment{}, fmt.Errorf("load reconciliation: %w", err)
	}
	adjustment, err := domain.NewAdjustment(reconciliation, a.clock.Now())
	if err != nil {
		return domain.Adjustment{}, err
	}
	if err := a.repo.CreateAdjustment(ctx, adjustment); err != nil {
		return domain.Adjustment{}, fmt.Errorf("create adjustment: %w", err)
	}
	for index, line := range adjustment.Lines {
		movement, createErr := domain.NewMovement(adjustment.WarehouseID, line.SKUID, domain.MovementAdjustment, line.Quantity, "RECON-"+reconciliation.ID.String(), fmt.Sprintf("adjustment:%s:%d", adjustment.ID, index), actor, a.clock.Now(), a.clock.Now())
		if createErr != nil {
			_ = adjustment.MarkFailed(createErr.Error())
			_ = a.repo.SaveAdjustment(ctx, adjustment, 1)
			return adjustment, createErr
		}
		if _, _, appendErr := a.repo.AppendMovement(ctx, movement, true); appendErr != nil {
			_ = adjustment.MarkFailed(appendErr.Error())
			_ = a.repo.SaveAdjustment(ctx, adjustment, 1)
			return adjustment, fmt.Errorf("post adjustment line %d: %w", index, appendErr)
		}
	}
	version := adjustment.Version
	if err := adjustment.MarkPosted(a.clock.Now()); err != nil {
		return adjustment, err
	}
	if err := a.repo.SaveAdjustment(ctx, adjustment, version); err != nil {
		return adjustment, fmt.Errorf("save posted adjustment: %w", err)
	}
	reconciliationVersion := reconciliation.Version
	if err := reconciliation.MarkPosted(a.clock.Now()); err != nil {
		return adjustment, err
	}
	if err := a.repo.SaveReconciliation(ctx, reconciliation, reconciliationVersion); err != nil {
		return adjustment, fmt.Errorf("mark reconciliation posted: %w", err)
	}
	return adjustment, nil
}
