package domain

import (
	"fmt"
	"strings"
	"time"
)

type WarehouseStatus string

const (
	WarehouseOpen   WarehouseStatus = "OPEN"
	WarehouseFrozen WarehouseStatus = "FROZEN"
	WarehouseClosed WarehouseStatus = "CLOSED"
)

type Warehouse struct {
	ID        ID              `json:"id"`
	Code      string          `json:"code"`
	Name      string          `json:"name"`
	Timezone  string          `json:"timezone"`
	Status    WarehouseStatus `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Version   int64           `json:"version"`
}

func NewWarehouse(code, name, timezone string, now time.Time) (Warehouse, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	name, timezone = strings.TrimSpace(name), strings.TrimSpace(timezone)
	if code == "" || name == "" || timezone == "" {
		return Warehouse{}, fmt.Errorf("%w: warehouse fields are required", ErrInvalidArgument)
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Warehouse{}, fmt.Errorf("%w: invalid timezone: %v", ErrInvalidArgument, err)
	}
	now = now.UTC()
	return Warehouse{ID: NewID("wh"), Code: code, Name: name, Timezone: timezone, Status: WarehouseOpen, CreatedAt: now, UpdatedAt: now, Version: 1}, nil
}

func (w Warehouse) CanMoveStock() bool { return w.Status == WarehouseOpen }

func (w *Warehouse) Freeze(now time.Time) error {
	if w.Status != WarehouseOpen {
		return fmt.Errorf("%w: only open warehouse can freeze", ErrInvalidState)
	}
	w.Status, w.UpdatedAt = WarehouseFrozen, now.UTC()
	w.Version++
	return nil
}

func (w *Warehouse) Reopen(now time.Time) error {
	if w.Status != WarehouseFrozen {
		return fmt.Errorf("%w: only frozen warehouse can reopen", ErrInvalidState)
	}
	w.Status, w.UpdatedAt = WarehouseOpen, now.UTC()
	w.Version++
	return nil
}

func (w *Warehouse) Close(now time.Time) error {
	if w.Status == WarehouseClosed {
		return fmt.Errorf("%w: warehouse already closed", ErrInvalidState)
	}
	w.Status, w.UpdatedAt = WarehouseClosed, now.UTC()
	w.Version++
	return nil
}
