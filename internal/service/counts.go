package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

func (a *App) CreateCount(ctx context.Context, warehouseID domain.ID, reference string) (domain.CycleCount, error) {
	warehouse, err := a.repo.GetWarehouse(ctx, warehouseID)
	if err != nil {
		return domain.CycleCount{}, fmt.Errorf("load warehouse: %w", err)
	}
	if warehouse.Status == domain.WarehouseClosed {
		return domain.CycleCount{}, fmt.Errorf("%w: warehouse closed", domain.ErrInvalidState)
	}
	reference, err = NormalizeReference(reference)
	if err != nil {
		return domain.CycleCount{}, err
	}
	count, err := domain.NewCycleCount(warehouseID, reference, a.clock.Now())
	if err != nil {
		return domain.CycleCount{}, err
	}
	if err := a.repo.CreateCount(ctx, count); err != nil {
		return domain.CycleCount{}, fmt.Errorf("create count: %w", err)
	}
	return count, nil
}

func (a *App) StartCount(ctx context.Context, id domain.ID) (domain.CycleCount, error) {
	count, err := a.repo.GetCount(ctx, id)
	if err != nil {
		return domain.CycleCount{}, fmt.Errorf("load count: %w", err)
	}
	expected := count.Version
	if err := count.Start(a.clock.Now()); err != nil {
		return domain.CycleCount{}, err
	}
	if err := a.repo.SaveCount(ctx, count, expected); err != nil {
		return domain.CycleCount{}, fmt.Errorf("save count: %w", err)
	}
	return count, nil
}

type RecordCountInput struct {
	CountID     domain.ID
	SKUID       domain.ID
	ObservedQty int64
	CountedAt   time.Time
	Counter     string
	Note        string
}

func (a *App) RecordCount(ctx context.Context, input RecordCountInput) (domain.CycleCount, error) {
	count, err := a.repo.GetCount(ctx, input.CountID)
	if err != nil {
		return domain.CycleCount{}, fmt.Errorf("load count: %w", err)
	}
	if _, err := a.repo.GetSKU(ctx, input.SKUID); err != nil {
		return domain.CycleCount{}, fmt.Errorf("load sku: %w", err)
	}
	if input.CountedAt.IsZero() {
		input.CountedAt = a.clock.Now()
	}
	expected := count.Version
	if err := count.RecordLine(input.SKUID, input.ObservedQty, input.CountedAt, strings.TrimSpace(input.Counter), strings.TrimSpace(input.Note)); err != nil {
		return domain.CycleCount{}, err
	}
	if err := a.repo.SaveCount(ctx, count, expected); err != nil {
		return domain.CycleCount{}, fmt.Errorf("save count line: %w", err)
	}
	return count, nil
}

func (a *App) SubmitCount(ctx context.Context, id domain.ID) (domain.CycleCount, error) {
	count, err := a.repo.GetCount(ctx, id)
	if err != nil {
		return domain.CycleCount{}, fmt.Errorf("load count: %w", err)
	}
	expected := count.Version
	if err := count.Submit(a.clock.Now()); err != nil {
		return domain.CycleCount{}, err
	}
	if err := a.repo.SaveCount(ctx, count, expected); err != nil {
		return domain.CycleCount{}, fmt.Errorf("submit count: %w", err)
	}
	return count, nil
}

func (a *App) CancelCount(ctx context.Context, id domain.ID) (domain.CycleCount, error) {
	count, err := a.repo.GetCount(ctx, id)
	if err != nil {
		return domain.CycleCount{}, fmt.Errorf("load count: %w", err)
	}
	expected := count.Version
	if err := count.Cancel(a.clock.Now()); err != nil {
		return domain.CycleCount{}, err
	}
	if err := a.repo.SaveCount(ctx, count, expected); err != nil {
		return domain.CycleCount{}, fmt.Errorf("cancel count: %w", err)
	}
	return count, nil
}
