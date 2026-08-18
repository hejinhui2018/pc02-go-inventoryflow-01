package store

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
)

type State struct {
	SchemaVersion   int                                 `json:"schema_version"`
	Revision        int64                               `json:"revision"`
	UpdatedAt       time.Time                           `json:"updated_at"`
	SKUs            map[domain.ID]domain.SKU            `json:"skus"`
	Warehouses      map[domain.ID]domain.Warehouse      `json:"warehouses"`
	Positions       map[string]domain.Position          `json:"positions"`
	Movements       map[domain.ID]domain.Movement       `json:"movements"`
	MovementOrder   []domain.ID                         `json:"movement_order"`
	Idempotency     map[string]domain.ID                `json:"idempotency"`
	Counts          map[domain.ID]domain.CycleCount     `json:"counts"`
	Reconciliations map[domain.ID]domain.Reconciliation `json:"reconciliations"`
	Approvals       map[domain.ID]domain.Approval       `json:"approvals"`
	Adjustments     map[domain.ID]domain.Adjustment     `json:"adjustments"`
}

func NewState() State {
	return State{SchemaVersion: 1, SKUs: map[domain.ID]domain.SKU{}, Warehouses: map[domain.ID]domain.Warehouse{}, Positions: map[string]domain.Position{}, Movements: map[domain.ID]domain.Movement{}, MovementOrder: []domain.ID{}, Idempotency: map[string]domain.ID{}, Counts: map[domain.ID]domain.CycleCount{}, Reconciliations: map[domain.ID]domain.Reconciliation{}, Approvals: map[domain.ID]domain.Approval{}, Adjustments: map[domain.ID]domain.Adjustment{}}
}

func (s *State) Normalize() {
	if s.SchemaVersion == 0 {
		s.SchemaVersion = 1
	}
	if s.SKUs == nil {
		s.SKUs = map[domain.ID]domain.SKU{}
	}
	if s.Warehouses == nil {
		s.Warehouses = map[domain.ID]domain.Warehouse{}
	}
	if s.Positions == nil {
		s.Positions = map[string]domain.Position{}
	}
	if s.Movements == nil {
		s.Movements = map[domain.ID]domain.Movement{}
	}
	if s.MovementOrder == nil {
		s.MovementOrder = []domain.ID{}
	}
	if s.Idempotency == nil {
		s.Idempotency = map[string]domain.ID{}
	}
	if s.Counts == nil {
		s.Counts = map[domain.ID]domain.CycleCount{}
	}
	if s.Reconciliations == nil {
		s.Reconciliations = map[domain.ID]domain.Reconciliation{}
	}
	if s.Approvals == nil {
		s.Approvals = map[domain.ID]domain.Approval{}
	}
	if s.Adjustments == nil {
		s.Adjustments = map[domain.ID]domain.Adjustment{}
	}
}

func (s State) Clone() (State, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return State{}, fmt.Errorf("marshal state clone: %w", err)
	}
	var cloned State
	if err := json.Unmarshal(raw, &cloned); err != nil {
		return State{}, fmt.Errorf("unmarshal state clone: %w", err)
	}
	cloned.Normalize()
	return cloned, nil
}

func (s State) Validate() error {
	if s.SchemaVersion != 1 || s.Revision < 0 {
		return fmt.Errorf("invalid state metadata")
	}
	for id, sku := range s.SKUs {
		if id != sku.ID {
			return fmt.Errorf("sku key mismatch")
		}
		if err := sku.Validate(); err != nil {
			return err
		}
	}
	for key, position := range s.Positions {
		if key != domain.PositionKey(position.WarehouseID, position.SKUID) {
			return fmt.Errorf("position key mismatch")
		}
		if err := position.Validate(); err != nil {
			return err
		}
	}
	for _, id := range s.MovementOrder {
		if _, ok := s.Movements[id]; !ok {
			return fmt.Errorf("movement order references missing movement %s", id)
		}
	}
	return nil
}
