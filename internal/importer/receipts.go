package importer

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/domain"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
)

type CatalogResolver interface {
	WarehouseByCode(context.Context, string) (domain.Warehouse, error)
	SKUByCode(context.Context, string) (domain.SKU, error)
}

type ReceiptImporter struct {
	app     *service.App
	catalog CatalogResolver
	actor   string
}

func NewReceiptImporter(app *service.App, catalog CatalogResolver, actor string) (*ReceiptImporter, error) {
	if app == nil || catalog == nil || actor == "" {
		return nil, fmt.Errorf("receipt importer dependencies are required")
	}
	return &ReceiptImporter{app: app, catalog: catalog, actor: actor}, nil
}

func (i *ReceiptImporter) Import(ctx context.Context, reader io.Reader) (Result, error) {
	table, err := ReadCSV(reader, "warehouse_code", "sku_code", "quantity", "receipt_no", "idempotency_key", "occurred_at")
	if err != nil {
		return Result{}, err
	}
	result := Result{Errors: []RowError{}}
	for _, row := range table.Rows {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if err := i.importRow(ctx, row); err != nil {
			result.AddError(row.Number, err)
		} else {
			result.AddSuccess()
		}
	}
	return result, result.Error()
}

func (i *ReceiptImporter) importRow(ctx context.Context, row Row) error {
	warehouseCode, err := row.Required("warehouse_code")
	if err != nil {
		return err
	}
	skuCode, err := row.Required("sku_code")
	if err != nil {
		return err
	}
	quantityText, err := row.Required("quantity")
	if err != nil {
		return err
	}
	receipt, err := row.Required("receipt_no")
	if err != nil {
		return err
	}
	key, err := row.Required("idempotency_key")
	if err != nil {
		return err
	}
	timestamp, err := row.Required("occurred_at")
	if err != nil {
		return err
	}
	quantity, err := strconv.ParseInt(quantityText, 10, 64)
	if err != nil || quantity <= 0 {
		return fmt.Errorf("quantity must be a positive integer")
	}
	occurredAt, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return fmt.Errorf("occurred_at must use RFC3339: %w", err)
	}
	warehouse, err := i.catalog.WarehouseByCode(ctx, warehouseCode)
	if err != nil {
		return fmt.Errorf("warehouse %s: %w", warehouseCode, err)
	}
	sku, err := i.catalog.SKUByCode(ctx, skuCode)
	if err != nil {
		return fmt.Errorf("sku %s: %w", skuCode, err)
	}
	_, err = i.app.Receive(ctx, warehouse.ID, sku.ID, quantity, receipt, key, i.actor, occurredAt)
	return err
}
