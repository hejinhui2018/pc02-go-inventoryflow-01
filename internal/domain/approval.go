package domain

import (
	"fmt"
	"strings"
	"time"
)

type ApprovalDecision string

const (
	DecisionPending  ApprovalDecision = "PENDING"
	DecisionApproved ApprovalDecision = "APPROVED"
	DecisionRejected ApprovalDecision = "REJECTED"
)

type Approval struct {
	ID               ID               `json:"id"`
	ReconciliationID ID               `json:"reconciliation_id"`
	RequestedBy      string           `json:"requested_by"`
	RequestedAt      time.Time        `json:"requested_at"`
	Decision         ApprovalDecision `json:"decision"`
	DecidedBy        string           `json:"decided_by,omitempty"`
	DecidedAt        *time.Time       `json:"decided_at,omitempty"`
	Comment          string           `json:"comment,omitempty"`
	Version          int64            `json:"version"`
}

func NewApproval(reconciliationID ID, requestedBy string, now time.Time) (Approval, error) {
	requestedBy = strings.TrimSpace(requestedBy)
	if reconciliationID.Empty() || requestedBy == "" {
		return Approval{}, fmt.Errorf("%w: approval target and requester required", ErrInvalidArgument)
	}
	return Approval{ID: NewID("approval"), ReconciliationID: reconciliationID, RequestedBy: requestedBy, RequestedAt: now.UTC(), Decision: DecisionPending, Version: 1}, nil
}

func (a *Approval) Decide(decision ApprovalDecision, actor, comment string, now time.Time) error {
	if a.Decision != DecisionPending {
		return fmt.Errorf("%w: approval already decided", ErrInvalidState)
	}
	if decision != DecisionApproved && decision != DecisionRejected {
		return fmt.Errorf("%w: invalid approval decision", ErrInvalidArgument)
	}
	actor, comment = strings.TrimSpace(actor), strings.TrimSpace(comment)
	if actor == "" || decision == DecisionRejected && comment == "" {
		return fmt.Errorf("%w: decision actor and rejection comment required", ErrInvalidArgument)
	}
	at := now.UTC()
	a.Decision, a.DecidedBy, a.DecidedAt, a.Comment = decision, actor, &at, comment
	a.Version++
	return nil
}
