package domain

import (
	"fmt"
	"strings"
	"time"
)

type SKUStatus string

const (
	SKUActive   SKUStatus = "ACTIVE"
	SKUInactive SKUStatus = "INACTIVE"
)

type SKU struct {
	ID        ID        `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Unit      string    `json:"unit"`
	Category  string    `json:"category"`
	Status    SKUStatus `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int64     `json:"version"`
}

func NewSKU(code, name, unit, category string, now time.Time) (SKU, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	unit = strings.TrimSpace(unit)
	category = strings.TrimSpace(category)
	if code == "" || name == "" || unit == "" {
		return SKU{}, fmt.Errorf("%w: sku code, name and unit are required", ErrInvalidArgument)
	}
	if len(code) > 40 || len(name) > 120 || len(unit) > 24 || len(category) > 80 {
		return SKU{}, fmt.Errorf("%w: sku field too long", ErrInvalidArgument)
	}
	now = now.UTC()
	return SKU{ID: NewID("sku"), Code: code, Name: name, Unit: unit, Category: category, Status: SKUActive, CreatedAt: now, UpdatedAt: now, Version: 1}, nil
}

func (s SKU) Validate() error {
	if s.ID.Empty() || strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Unit) == "" {
		return fmt.Errorf("%w: incomplete sku", ErrInvalidArgument)
	}
	if s.Status != SKUActive && s.Status != SKUInactive {
		return fmt.Errorf("%w: unknown sku status %q", ErrInvalidArgument, s.Status)
	}
	if s.Version < 1 || s.CreatedAt.IsZero() || s.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: invalid sku metadata", ErrInvalidArgument)
	}
	return nil
}

func (s *SKU) Rename(name, category string, now time.Time) error {
	name = strings.TrimSpace(name)
	category = strings.TrimSpace(category)
	if name == "" || len(name) > 120 || len(category) > 80 {
		return fmt.Errorf("%w: invalid sku name or category", ErrInvalidArgument)
	}
	s.Name, s.Category, s.UpdatedAt = name, category, now.UTC()
	s.Version++
	return nil
}

func (s *SKU) SetStatus(status SKUStatus, now time.Time) error {
	if status != SKUActive && status != SKUInactive {
		return fmt.Errorf("%w: unknown sku status", ErrInvalidArgument)
	}
	s.Status, s.UpdatedAt = status, now.UTC()
	s.Version++
	return nil
}
