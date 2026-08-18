package service

import (
	"context"
	"fmt"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (a *App) DecideApproval(ctx context.Context, approvalID domain.ID, decision domain.ApprovalDecision, actor, comment string) (domain.Approval, domain.Reconciliation, error) {
	approval, err := a.repo.GetApproval(ctx, approvalID)
	if err != nil {
		return domain.Approval{}, domain.Reconciliation{}, fmt.Errorf("load approval: %w", err)
	}
	reconciliation, err := a.repo.GetReconciliation(ctx, approval.ReconciliationID)
	if err != nil {
		return domain.Approval{}, domain.Reconciliation{}, fmt.Errorf("load reconciliation: %w", err)
	}
	approvalVersion, reconciliationVersion := approval.Version, reconciliation.Version
	if err := approval.Decide(decision, actor, comment, a.clock.Now()); err != nil {
		return domain.Approval{}, domain.Reconciliation{}, err
	}
	if decision == domain.DecisionApproved {
		err = reconciliation.Approve(a.clock.Now())
	} else {
		err = reconciliation.Reject(a.clock.Now())
	}
	if err != nil {
		return domain.Approval{}, domain.Reconciliation{}, err
	}
	if err := a.repo.SaveApproval(ctx, approval, approvalVersion); err != nil {
		return domain.Approval{}, domain.Reconciliation{}, fmt.Errorf("save approval: %w", err)
	}
	if err := a.repo.SaveReconciliation(ctx, reconciliation, reconciliationVersion); err != nil {
		return domain.Approval{}, domain.Reconciliation{}, fmt.Errorf("save reconciliation decision: %w", err)
	}
	return approval, reconciliation, nil
}
