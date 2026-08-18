package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

type CreateSKUInput struct{ Code, Name, Unit, Category string }

func (a *App) CreateSKU(ctx context.Context, input CreateSKUInput) (domain.SKU, error) {
	sku, err := domain.NewSKU(input.Code, input.Name, input.Unit, input.Category, a.clock.Now())
	if err != nil {
		return domain.SKU{}, err
	}
	if err := a.repo.CreateSKU(ctx, sku); err != nil {
		return domain.SKU{}, fmt.Errorf("create sku: %w", err)
	}
	return sku, nil
}

func (a *App) RenameSKU(ctx context.Context, id domain.ID, name, category string) (domain.SKU, error) {
	sku, err := a.repo.GetSKU(ctx, id)
	if err != nil {
		return domain.SKU{}, fmt.Errorf("load sku: %w", err)
	}
	expected := sku.Version
	if err := sku.Rename(name, category, a.clock.Now()); err != nil {
		return domain.SKU{}, err
	}
	if err := a.repo.SaveSKU(ctx, sku, expected); err != nil {
		return domain.SKU{}, fmt.Errorf("save sku: %w", err)
	}
	return sku, nil
}

func (a *App) SetSKUActive(ctx context.Context, id domain.ID, active bool) (domain.SKU, error) {
	sku, err := a.repo.GetSKU(ctx, id)
	if err != nil {
		return domain.SKU{}, fmt.Errorf("load sku: %w", err)
	}
	expected, status := sku.Version, domain.SKUInactive
	if active {
		status = domain.SKUActive
	}
	if err := sku.SetStatus(status, a.clock.Now()); err != nil {
		return domain.SKU{}, err
	}
	if err := a.repo.SaveSKU(ctx, sku, expected); err != nil {
		return domain.SKU{}, fmt.Errorf("save sku: %w", err)
	}
	return sku, nil
}

type CreateWarehouseInput struct{ Code, Name, Timezone string }

func (a *App) CreateWarehouse(ctx context.Context, input CreateWarehouseInput) (domain.Warehouse, error) {
	warehouse, err := domain.NewWarehouse(input.Code, input.Name, input.Timezone, a.clock.Now())
	if err != nil {
		return domain.Warehouse{}, err
	}
	if err := a.repo.CreateWarehouse(ctx, warehouse); err != nil {
		return domain.Warehouse{}, fmt.Errorf("create warehouse: %w", err)
	}
	return warehouse, nil
}

func (a *App) FreezeWarehouse(ctx context.Context, id domain.ID) (domain.Warehouse, error) {
	warehouse, err := a.repo.GetWarehouse(ctx, id)
	if err != nil {
		return domain.Warehouse{}, fmt.Errorf("load warehouse: %w", err)
	}
	expected := warehouse.Version
	if err := warehouse.Freeze(a.clock.Now()); err != nil {
		return domain.Warehouse{}, err
	}
	if err := a.repo.SaveWarehouse(ctx, warehouse, expected); err != nil {
		return domain.Warehouse{}, fmt.Errorf("save warehouse: %w", err)
	}
	return warehouse, nil
}

func NormalizeReference(value string) (string, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" || len(value) > 80 {
		return "", fmt.Errorf("%w: invalid reference", domain.ErrInvalidArgument)
	}
	return value, nil
}
