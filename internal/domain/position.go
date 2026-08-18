package domain

import (
	"fmt"
	"time"
)

type Position struct {
	WarehouseID  ID        `json:"warehouse_id"`
	SKUID        ID        `json:"sku_id"`
	OnHand       int64     `json:"on_hand"`
	LastMovement ID        `json:"last_movement"`
	UpdatedAt    time.Time `json:"updated_at"`
	Version      int64     `json:"version"`
}

func PositionKey(warehouseID, skuID ID) string {
	return warehouseID.String() + ":" + skuID.String()
}

func NewPosition(warehouseID, skuID ID) Position {
	return Position{WarehouseID: warehouseID, SKUID: skuID, Version: 1}
}

func (p Position) Validate() error {
	if p.WarehouseID.Empty() || p.SKUID.Empty() || p.Version < 1 {
		return fmt.Errorf("%w: invalid position", ErrInvalidArgument)
	}
	return nil
}

func (p *Position) Apply(movement Movement, allowNegative bool) error {
	if movement.WarehouseID != p.WarehouseID || movement.SKUID != p.SKUID {
		return fmt.Errorf("%w: movement scope mismatch", ErrInvalidArgument)
	}
	next := p.OnHand + movement.QuantityDelta
	if next < 0 && !allowNegative {
		return fmt.Errorf("%w: available=%d requested=%d", ErrInsufficientStock, p.OnHand, -movement.QuantityDelta)
	}
	p.OnHand = next
	p.LastMovement = movement.ID
	p.UpdatedAt = movement.RecordedAt.UTC()
	p.Version++
	return nil
}

type BalancePoint struct {
	WarehouseID ID        `json:"warehouse_id"`
	SKUID       ID        `json:"sku_id"`
	At          time.Time `json:"at"`
	Quantity    int64     `json:"quantity"`
	Movements   int       `json:"movements"`
}
