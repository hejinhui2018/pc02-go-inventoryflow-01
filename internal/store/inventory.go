package store

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (m *Memory) AppendMovement(ctx context.Context, movement domain.Movement, allowNegative bool) (domain.Position, bool, error) {
	var position domain.Position
	var duplicate bool
	err := m.write(ctx, func(state *State) error {
		if priorID, ok := state.Idempotency[movement.IdempotencyKey]; ok {
			prior := state.Movements[priorID]
			if prior.WarehouseID != movement.WarehouseID || prior.SKUID != movement.SKUID || prior.QuantityDelta != movement.QuantityDelta || prior.Kind != movement.Kind || prior.Reference != movement.Reference {
				return fmt.Errorf("%w: idempotency key has different payload", domain.ErrVersionConflict)
			}
			position = state.Positions[domain.PositionKey(prior.WarehouseID, prior.SKUID)]
			duplicate = true
			return nil
		}
		warehouse, ok := state.Warehouses[movement.WarehouseID]
		if !ok {
			return fmt.Errorf("%w: warehouse", domain.ErrNotFound)
		}
		if !warehouse.CanMoveStock() {
			return fmt.Errorf("%w: warehouse is %s", domain.ErrInvalidState, warehouse.Status)
		}
		if _, ok := state.SKUs[movement.SKUID]; !ok {
			return fmt.Errorf("%w: sku", domain.ErrNotFound)
		}
		key := domain.PositionKey(movement.WarehouseID, movement.SKUID)
		position, ok = state.Positions[key]
		if !ok {
			position = domain.NewPosition(movement.WarehouseID, movement.SKUID)
		}
		if err := position.Apply(movement, allowNegative); err != nil {
			return err
		}
		state.Positions[key] = position
		state.Movements[movement.ID] = movement
		state.MovementOrder = append(state.MovementOrder, movement.ID)
		state.Idempotency[movement.IdempotencyKey] = movement.ID
		return nil
	})
	return position, duplicate, err
}

func (m *Memory) GetMovementByIdempotency(ctx context.Context, key string) (domain.Movement, error) {
	var result domain.Movement
	err := m.read(ctx, func(state State) error {
		id, ok := state.Idempotency[key]
		if !ok {
			return domain.ErrNotFound
		}
		result = state.Movements[id]
		return nil
	})
	return result, err
}

func (m *Memory) GetPosition(ctx context.Context, warehouseID, skuID domain.ID) (domain.Position, error) {
	var result domain.Position
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.Positions[domain.PositionKey(warehouseID, skuID)]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}

func (m *Memory) ListPositions(ctx context.Context, warehouseID domain.ID) ([]domain.Position, error) {
	var result []domain.Position
	err := m.read(ctx, func(state State) error {
		for _, item := range state.Positions {
			if warehouseID.Empty() || item.WarehouseID == warehouseID {
				result = append(result, item)
			}
		}
		sort.Slice(result, func(i, j int) bool {
			if result[i].WarehouseID == result[j].WarehouseID {
				return result[i].SKUID < result[j].SKUID
			}
			return result[i].WarehouseID < result[j].WarehouseID
		})
		return nil
	})
	return result, err
}

func (m *Memory) ListMovements(ctx context.Context, warehouseID, skuID domain.ID, from, to time.Time) ([]domain.Movement, error) {
	var result []domain.Movement
	err := m.read(ctx, func(state State) error {
		for _, id := range state.MovementOrder {
			movement := state.Movements[id]
			if !warehouseID.Empty() && movement.WarehouseID != warehouseID {
				continue
			}
			if !skuID.Empty() && movement.SKUID != skuID {
				continue
			}
			if !from.IsZero() && movement.OccurredAt.Before(from) {
				continue
			}
			if !to.IsZero() && movement.OccurredAt.After(to) {
				continue
			}
			result = append(result, movement)
		}
		sort.SliceStable(result, func(i, j int) bool {
			if result[i].OccurredAt.Equal(result[j].OccurredAt) {
				return result[i].RecordedAt.Before(result[j].RecordedAt)
			}
			return result[i].OccurredAt.Before(result[j].OccurredAt)
		})
		return nil
	})
	return result, err
}

func (m *Memory) BalanceAt(ctx context.Context, warehouseID, skuID domain.ID, at time.Time) (domain.BalancePoint, error) {
	if at.IsZero() {
		return domain.BalancePoint{}, fmt.Errorf("%w: balance timestamp required", domain.ErrInvalidArgument)
	}
	point := domain.BalancePoint{WarehouseID: warehouseID, SKUID: skuID, At: at.UTC()}
	err := m.read(ctx, func(state State) error {
		if _, ok := state.Warehouses[warehouseID]; !ok {
			return fmt.Errorf("%w: warehouse", domain.ErrNotFound)
		}
		if _, ok := state.SKUs[skuID]; !ok {
			return fmt.Errorf("%w: sku", domain.ErrNotFound)
		}
		for _, id := range state.MovementOrder {
			movement := state.Movements[id]
			if movement.WarehouseID == warehouseID && movement.SKUID == skuID && !movement.OccurredAt.After(at) {
				point.Quantity += movement.QuantityDelta
				point.Movements++
			}
		}
		return nil
	})
	return point, err
}
