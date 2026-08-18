package service

import (
	"context"
	"fmt"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

// ReconcileCount resolves physical observations and opens the downstream
// approval workflow when the configured variance threshold is exceeded.
func (a *App) ReconcileCount(ctx context.Context, countID domain.ID, actor string) (domain.Reconciliation, *domain.Approval, error) {
	count, err := a.repo.GetCount(ctx, countID)
	if err != nil {
		return domain.Reconciliation{}, nil, fmt.Errorf("load count: %w", err)
	}
	if count.Status != domain.CountSubmitted {
		return domain.Reconciliation{}, nil, fmt.Errorf("%w: count must be submitted", domain.ErrInvalidState)
	}
	expected := make(map[domain.ID]int64, len(count.Lines))
	for _, line := range count.Lines {
		balance, err := a.repo.BalanceAt(ctx, count.WarehouseID, line.SKUID, line.CountedAt)
		if err != nil {
			return domain.Reconciliation{}, nil, fmt.Errorf("resolve balance for sku %s: %w", line.SKUID, err)
		}
		expected[line.ID] = balance.Quantity
	}
	reconciliation, err := domain.NewReconciliation(count, expected, a.clock.Now())
	if err != nil {
		return domain.Reconciliation{}, nil, err
	}
	if err := a.repo.CreateReconciliation(ctx, reconciliation); err != nil {
		return domain.Reconciliation{}, nil, fmt.Errorf("create reconciliation: %w", err)
	}
	countVersion := count.Version
	if err := count.MarkReconciled(a.clock.Now()); err != nil {
		return domain.Reconciliation{}, nil, err
	}
	if err := a.repo.SaveCount(ctx, count, countVersion); err != nil {
		return domain.Reconciliation{}, nil, fmt.Errorf("close count: %w", err)
	}
	if !reconciliation.RequiresApproval(a.config.ApprovalThreshold) {
		version := reconciliation.Version
		if err := reconciliation.Approve(a.clock.Now()); err != nil {
			return domain.Reconciliation{}, nil, err
		}
		if err := a.repo.SaveReconciliation(ctx, reconciliation, version); err != nil {
			return domain.Reconciliation{}, nil, fmt.Errorf("auto approve reconciliation: %w", err)
		}
		return reconciliation, nil, nil
	}
	approval, err := domain.NewApproval(reconciliation.ID, actor, a.clock.Now())
	if err != nil {
		return domain.Reconciliation{}, nil, err
	}
	if err := a.repo.CreateApproval(ctx, approval); err != nil {
		return domain.Reconciliation{}, nil, fmt.Errorf("create approval: %w", err)
	}
	return reconciliation, &approval, nil
}
