package store

import (
	"context"
	"sort"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (m *Memory) CreateCount(ctx context.Context, count domain.CycleCount) error {
	return m.write(ctx, func(state *State) error {
		if _, ok := state.Counts[count.ID]; ok {
			return domain.ErrAlreadyExists
		}
		state.Counts[count.ID] = count
		return nil
	})
}
func (m *Memory) GetCount(ctx context.Context, id domain.ID) (domain.CycleCount, error) {
	var result domain.CycleCount
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.Counts[id]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}
func (m *Memory) ListCounts(ctx context.Context, warehouseID domain.ID) ([]domain.CycleCount, error) {
	var result []domain.CycleCount
	err := m.read(ctx, func(state State) error {
		for _, item := range state.Counts {
			if warehouseID.Empty() || item.WarehouseID == warehouseID {
				result = append(result, item)
			}
		}
		sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
		return nil
	})
	return result, err
}
func (m *Memory) SaveCount(ctx context.Context, count domain.CycleCount, expected int64) error {
	return m.write(ctx, func(state *State) error {
		current, ok := state.Counts[count.ID]
		if !ok {
			return domain.ErrNotFound
		}
		if current.Version != expected || count.Version != expected+1 {
			return domain.ErrVersionConflict
		}
		state.Counts[count.ID] = count
		return nil
	})
}

func (m *Memory) CreateReconciliation(ctx context.Context, item domain.Reconciliation) error {
	return m.write(ctx, func(state *State) error {
		if _, ok := state.Reconciliations[item.ID]; ok {
			return domain.ErrAlreadyExists
		}
		for _, existing := range state.Reconciliations {
			if existing.CountID == item.CountID {
				return domain.ErrAlreadyExists
			}
		}
		state.Reconciliations[item.ID] = item
		return nil
	})
}
func (m *Memory) GetReconciliation(ctx context.Context, id domain.ID) (domain.Reconciliation, error) {
	var result domain.Reconciliation
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.Reconciliations[id]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}
func (m *Memory) ListReconciliations(ctx context.Context, warehouseID domain.ID) ([]domain.Reconciliation, error) {
	var result []domain.Reconciliation
	err := m.read(ctx, func(state State) error {
		for _, item := range state.Reconciliations {
			if warehouseID.Empty() || item.WarehouseID == warehouseID {
				result = append(result, item)
			}
		}
		sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
		return nil
	})
	return result, err
}
func (m *Memory) SaveReconciliation(ctx context.Context, item domain.Reconciliation, expected int64) error {
	return m.write(ctx, func(state *State) error {
		current, ok := state.Reconciliations[item.ID]
		if !ok {
			return domain.ErrNotFound
		}
		if current.Version != expected || item.Version != expected+1 {
			return domain.ErrVersionConflict
		}
		state.Reconciliations[item.ID] = item
		return nil
	})
}

func (m *Memory) CreateApproval(ctx context.Context, item domain.Approval) error {
	return m.write(ctx, func(state *State) error {
		if _, ok := state.Approvals[item.ID]; ok {
			return domain.ErrAlreadyExists
		}
		state.Approvals[item.ID] = item
		return nil
	})
}
func (m *Memory) GetApproval(ctx context.Context, id domain.ID) (domain.Approval, error) {
	var result domain.Approval
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.Approvals[id]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}
func (m *Memory) SaveApproval(ctx context.Context, item domain.Approval, expected int64) error {
	return m.write(ctx, func(state *State) error {
		current, ok := state.Approvals[item.ID]
		if !ok {
			return domain.ErrNotFound
		}
		if current.Version != expected || item.Version != expected+1 {
			return domain.ErrVersionConflict
		}
		state.Approvals[item.ID] = item
		return nil
	})
}

func (m *Memory) CreateAdjustment(ctx context.Context, item domain.Adjustment) error {
	return m.write(ctx, func(state *State) error {
		if _, ok := state.Adjustments[item.ID]; ok {
			return domain.ErrAlreadyExists
		}
		for _, existing := range state.Adjustments {
			if existing.ReconciliationID == item.ReconciliationID {
				return domain.ErrAlreadyExists
			}
		}
		state.Adjustments[item.ID] = item
		return nil
	})
}
func (m *Memory) GetAdjustment(ctx context.Context, id domain.ID) (domain.Adjustment, error) {
	var result domain.Adjustment
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.Adjustments[id]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}
func (m *Memory) ListAdjustments(ctx context.Context, warehouseID domain.ID) ([]domain.Adjustment, error) {
	var result []domain.Adjustment
	err := m.read(ctx, func(state State) error {
		for _, item := range state.Adjustments {
			if warehouseID.Empty() || item.WarehouseID == warehouseID {
				result = append(result, item)
			}
		}
		sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
		return nil
	})
	return result, err
}
func (m *Memory) SaveAdjustment(ctx context.Context, item domain.Adjustment, expected int64) error {
	return m.write(ctx, func(state *State) error {
		current, ok := state.Adjustments[item.ID]
		if !ok {
			return domain.ErrNotFound
		}
		if current.Version != expected || item.Version != expected+1 {
			return domain.ErrVersionConflict
		}
		state.Adjustments[item.ID] = item
		return nil
	})
}
