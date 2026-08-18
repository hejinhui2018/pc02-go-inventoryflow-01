package domain

import (
	"fmt"
	"strings"
	"time"
)

type MovementKind string

const (
	MovementOpening     MovementKind = "OPENING"
	MovementReceipt     MovementKind = "RECEIPT"
	MovementShipment    MovementKind = "SHIPMENT"
	MovementAdjustment  MovementKind = "ADJUSTMENT"
	MovementTransferIn  MovementKind = "TRANSFER_IN"
	MovementTransferOut MovementKind = "TRANSFER_OUT"
)

type Movement struct {
	ID             ID           `json:"id"`
	WarehouseID    ID           `json:"warehouse_id"`
	SKUID          ID           `json:"sku_id"`
	Kind           MovementKind `json:"kind"`
	QuantityDelta  int64        `json:"quantity_delta"`
	Reference      string       `json:"reference"`
	IdempotencyKey string       `json:"idempotency_key"`
	OccurredAt     time.Time    `json:"occurred_at"`
	RecordedAt     time.Time    `json:"recorded_at"`
	Actor          string       `json:"actor"`
}

func NewMovement(warehouseID, skuID ID, kind MovementKind, delta int64, reference, idempotencyKey, actor string, occurredAt, recordedAt time.Time) (Movement, error) {
	if warehouseID.Empty() || skuID.Empty() || delta == 0 {
		return Movement{}, fmt.Errorf("%w: warehouse, sku and nonzero quantity required", ErrInvalidArgument)
	}
	if !kind.Valid() {
		return Movement{}, fmt.Errorf("%w: unknown movement kind %q", ErrInvalidArgument, kind)
	}
	if kind.RequiresPositive() && delta < 0 || kind.RequiresNegative() && delta > 0 {
		return Movement{}, fmt.Errorf("%w: quantity sign does not match movement kind", ErrInvalidArgument)
	}
	reference, idempotencyKey, actor = strings.TrimSpace(reference), strings.TrimSpace(idempotencyKey), strings.TrimSpace(actor)
	if reference == "" || idempotencyKey == "" || actor == "" || occurredAt.IsZero() || recordedAt.IsZero() {
		return Movement{}, fmt.Errorf("%w: movement metadata required", ErrInvalidArgument)
	}
	return Movement{ID: NewID("mov"), WarehouseID: warehouseID, SKUID: skuID, Kind: kind, QuantityDelta: delta, Reference: reference, IdempotencyKey: idempotencyKey, Actor: actor, OccurredAt: occurredAt.UTC(), RecordedAt: recordedAt.UTC()}, nil
}

func (k MovementKind) Valid() bool {
	switch k {
	case MovementOpening, MovementReceipt, MovementShipment, MovementAdjustment, MovementTransferIn, MovementTransferOut:
		return true
	default:
		return false
	}
}

func (k MovementKind) RequiresPositive() bool {
	return k == MovementOpening || k == MovementReceipt || k == MovementTransferIn
}

func (k MovementKind) RequiresNegative() bool {
	return k == MovementShipment || k == MovementTransferOut
}

func (m Movement) Validate() error {
	_, err := NewMovement(m.WarehouseID, m.SKUID, m.Kind, m.QuantityDelta, m.Reference, m.IdempotencyKey, m.Actor, m.OccurredAt, m.RecordedAt)
	return err
}
