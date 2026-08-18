package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

type MovementInput struct {
	WarehouseID    domain.ID
	SKUID          domain.ID
	Kind           domain.MovementKind
	Quantity       int64
	Reference      string
	IdempotencyKey string
	Actor          string
	OccurredAt     time.Time
}

type MovementResult struct {
	Movement  domain.Movement
	Position  domain.Position
	Duplicate bool
}

func (a *App) PostMovement(ctx context.Context, input MovementInput) (MovementResult, error) {
	reference, err := NormalizeReference(input.Reference)
	if err != nil {
		return MovementResult{}, err
	}
	if input.OccurredAt.IsZero() {
		input.OccurredAt = a.clock.Now()
	}
	movement, err := domain.NewMovement(input.WarehouseID, input.SKUID, input.Kind, input.Quantity, reference, strings.TrimSpace(input.IdempotencyKey), strings.TrimSpace(input.Actor), input.OccurredAt, a.clock.Now())
	if err != nil {
		return MovementResult{}, err
	}
	position, duplicate, err := a.repo.AppendMovement(ctx, movement, a.config.AllowNegativeStock)
	if err != nil {
		return MovementResult{}, fmt.Errorf("append movement: %w", err)
	}
	if duplicate {
		original, loadErr := a.repo.GetMovementByIdempotency(ctx, input.IdempotencyKey)
		if loadErr != nil {
			return MovementResult{}, fmt.Errorf("load duplicate movement: %w", loadErr)
		}
		movement = original
	}
	return MovementResult{Movement: movement, Position: position, Duplicate: duplicate}, nil
}

func (a *App) Receive(ctx context.Context, warehouseID, skuID domain.ID, quantity int64, receipt, key, actor string, occurredAt time.Time) (MovementResult, error) {
	if quantity <= 0 {
		return MovementResult{}, fmt.Errorf("%w: receipt quantity must be positive", domain.ErrInvalidArgument)
	}
	return a.PostMovement(ctx, MovementInput{WarehouseID: warehouseID, SKUID: skuID, Kind: domain.MovementReceipt, Quantity: quantity, Reference: receipt, IdempotencyKey: key, Actor: actor, OccurredAt: occurredAt})
}

func (a *App) Ship(ctx context.Context, warehouseID, skuID domain.ID, quantity int64, shipment, key, actor string, occurredAt time.Time) (MovementResult, error) {
	if quantity <= 0 {
		return MovementResult{}, fmt.Errorf("%w: shipment quantity must be positive", domain.ErrInvalidArgument)
	}
	return a.PostMovement(ctx, MovementInput{WarehouseID: warehouseID, SKUID: skuID, Kind: domain.MovementShipment, Quantity: -quantity, Reference: shipment, IdempotencyKey: key, Actor: actor, OccurredAt: occurredAt})
}

func (a *App) OpenBalance(ctx context.Context, warehouseID, skuID domain.ID, quantity int64, reference, actor string, occurredAt time.Time) (MovementResult, error) {
	if quantity <= 0 {
		return MovementResult{}, fmt.Errorf("%w: opening quantity must be positive", domain.ErrInvalidArgument)
	}
	return a.PostMovement(ctx, MovementInput{WarehouseID: warehouseID, SKUID: skuID, Kind: domain.MovementOpening, Quantity: quantity, Reference: reference, IdempotencyKey: "opening:" + warehouseID.String() + ":" + skuID.String(), Actor: actor, OccurredAt: occurredAt})
}

func (a *App) Transfer(ctx context.Context, from, to, skuID domain.ID, quantity int64, reference, key, actor string, occurredAt time.Time) (MovementResult, MovementResult, error) {
	if from == to || quantity <= 0 {
		return MovementResult{}, MovementResult{}, fmt.Errorf("%w: invalid transfer", domain.ErrInvalidArgument)
	}
	out, err := a.PostMovement(ctx, MovementInput{WarehouseID: from, SKUID: skuID, Kind: domain.MovementTransferOut, Quantity: -quantity, Reference: reference, IdempotencyKey: key + ":out", Actor: actor, OccurredAt: occurredAt})
	if err != nil {
		return MovementResult{}, MovementResult{}, err
	}
	in, err := a.PostMovement(ctx, MovementInput{WarehouseID: to, SKUID: skuID, Kind: domain.MovementTransferIn, Quantity: quantity, Reference: reference, IdempotencyKey: key + ":in", Actor: actor, OccurredAt: occurredAt})
	if err != nil {
		return out, MovementResult{}, fmt.Errorf("transfer destination failed after source posted: %w", err)
	}
	return out, in, nil
}
