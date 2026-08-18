package store

import (
	"context"
	"fmt"
	"sort"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (m *Memory) CreateSKU(ctx context.Context, sku domain.SKU) error {
	if err := sku.Validate(); err != nil {
		return err
	}
	return m.write(ctx, func(state *State) error {
		if _, ok := state.SKUs[sku.ID]; ok {
			return domain.ErrAlreadyExists
		}
		for _, existing := range state.SKUs {
			if existing.Code == sku.Code {
				return fmt.Errorf("%w: sku code %s", domain.ErrAlreadyExists, sku.Code)
			}
		}
		state.SKUs[sku.ID] = sku
		return nil
	})
}

func (m *Memory) GetSKU(ctx context.Context, id domain.ID) (domain.SKU, error) {
	var result domain.SKU
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.SKUs[id]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}

func (m *Memory) ListSKUs(ctx context.Context) ([]domain.SKU, error) {
	var result []domain.SKU
	err := m.read(ctx, func(state State) error {
		for _, item := range state.SKUs {
			result = append(result, item)
		}
		sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
		return nil
	})
	return result, err
}

func (m *Memory) SaveSKU(ctx context.Context, sku domain.SKU, expected int64) error {
	return m.write(ctx, func(state *State) error {
		current, ok := state.SKUs[sku.ID]
		if !ok {
			return domain.ErrNotFound
		}
		if current.Version != expected {
			return domain.ErrVersionConflict
		}
		if sku.Version != expected+1 {
			return fmt.Errorf("%w: sku version", domain.ErrVersionConflict)
		}
		state.SKUs[sku.ID] = sku
		return nil
	})
}

func (m *Memory) CreateWarehouse(ctx context.Context, warehouse domain.Warehouse) error {
	return m.write(ctx, func(state *State) error {
		if _, ok := state.Warehouses[warehouse.ID]; ok {
			return domain.ErrAlreadyExists
		}
		for _, existing := range state.Warehouses {
			if existing.Code == warehouse.Code {
				return fmt.Errorf("%w: warehouse code %s", domain.ErrAlreadyExists, warehouse.Code)
			}
		}
		state.Warehouses[warehouse.ID] = warehouse
		return nil
	})
}

func (m *Memory) GetWarehouse(ctx context.Context, id domain.ID) (domain.Warehouse, error) {
	var result domain.Warehouse
	err := m.read(ctx, func(state State) error {
		var ok bool
		result, ok = state.Warehouses[id]
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
	return result, err
}

func (m *Memory) ListWarehouses(ctx context.Context) ([]domain.Warehouse, error) {
	var result []domain.Warehouse
	err := m.read(ctx, func(state State) error {
		for _, item := range state.Warehouses {
			result = append(result, item)
		}
		sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
		return nil
	})
	return result, err
}

func (m *Memory) SaveWarehouse(ctx context.Context, warehouse domain.Warehouse, expected int64) error {
	return m.write(ctx, func(state *State) error {
		current, ok := state.Warehouses[warehouse.ID]
		if !ok {
			return domain.ErrNotFound
		}
		if current.Version != expected || warehouse.Version != expected+1 {
			return domain.ErrVersionConflict
		}
		state.Warehouses[warehouse.ID] = warehouse
		return nil
	})
}
