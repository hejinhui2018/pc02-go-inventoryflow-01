package store

import (
	"context"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

type Repository interface {
	CreateSKU(context.Context, domain.SKU) error
	GetSKU(context.Context, domain.ID) (domain.SKU, error)
	ListSKUs(context.Context) ([]domain.SKU, error)
	SaveSKU(context.Context, domain.SKU, int64) error
	CreateWarehouse(context.Context, domain.Warehouse) error
	GetWarehouse(context.Context, domain.ID) (domain.Warehouse, error)
	ListWarehouses(context.Context) ([]domain.Warehouse, error)
	SaveWarehouse(context.Context, domain.Warehouse, int64) error
	AppendMovement(context.Context, domain.Movement, bool) (domain.Position, bool, error)
	GetMovementByIdempotency(context.Context, string) (domain.Movement, error)
	GetPosition(context.Context, domain.ID, domain.ID) (domain.Position, error)
	ListPositions(context.Context, domain.ID) ([]domain.Position, error)
	ListMovements(context.Context, domain.ID, domain.ID, time.Time, time.Time) ([]domain.Movement, error)
	BalanceAt(context.Context, domain.ID, domain.ID, time.Time) (domain.BalancePoint, error)
	CreateCount(context.Context, domain.CycleCount) error
	GetCount(context.Context, domain.ID) (domain.CycleCount, error)
	ListCounts(context.Context, domain.ID) ([]domain.CycleCount, error)
	SaveCount(context.Context, domain.CycleCount, int64) error
	CreateReconciliation(context.Context, domain.Reconciliation) error
	GetReconciliation(context.Context, domain.ID) (domain.Reconciliation, error)
	ListReconciliations(context.Context, domain.ID) ([]domain.Reconciliation, error)
	SaveReconciliation(context.Context, domain.Reconciliation, int64) error
	CreateApproval(context.Context, domain.Approval) error
	GetApproval(context.Context, domain.ID) (domain.Approval, error)
	SaveApproval(context.Context, domain.Approval, int64) error
	CreateAdjustment(context.Context, domain.Adjustment) error
	GetAdjustment(context.Context, domain.ID) (domain.Adjustment, error)
	ListAdjustments(context.Context, domain.ID) ([]domain.Adjustment, error)
	SaveAdjustment(context.Context, domain.Adjustment, int64) error
	Snapshot(context.Context) (State, error)
}

type Persister interface{ Persist(State) error }
