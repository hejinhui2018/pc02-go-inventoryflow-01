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

type CountImporter struct {
	app     *service.App
	catalog CatalogResolver
}

func NewCountImporter(app *service.App, catalog CatalogResolver) (*CountImporter, error) {
	if app == nil || catalog == nil {
		return nil, fmt.Errorf("count importer dependencies are required")
	}
	return &CountImporter{app: app, catalog: catalog}, nil
}

func (i *CountImporter) Import(ctx context.Context, countID domain.ID, reader io.Reader) (Result, error) {
	if countID.Empty() {
		return Result{}, fmt.Errorf("count id is required")
	}
	table, err := ReadCSV(reader, "sku_code", "observed_qty", "counted_at", "counter")
	if err != nil {
		return Result{}, err
	}
	result := Result{Errors: []RowError{}}
	for _, row := range table.Rows {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if err := i.importRow(ctx, countID, row); err != nil {
			result.AddError(row.Number, err)
		} else {
			result.AddSuccess()
		}
	}
	return result, result.Error()
}

func (i *CountImporter) importRow(ctx context.Context, countID domain.ID, row Row) error {
	skuCode, err := row.Required("sku_code")
	if err != nil {
		return err
	}
	quantityText, err := row.Required("observed_qty")
	if err != nil {
		return err
	}
	timestamp, err := row.Required("counted_at")
	if err != nil {
		return err
	}
	counter, err := row.Required("counter")
	if err != nil {
		return err
	}
	quantity, err := strconv.ParseInt(quantityText, 10, 64)
	if err != nil || quantity < 0 {
		return fmt.Errorf("observed_qty must be a nonnegative integer")
	}
	countedAt, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return fmt.Errorf("counted_at must use RFC3339: %w", err)
	}
	sku, err := i.catalog.SKUByCode(ctx, skuCode)
	if err != nil {
		return fmt.Errorf("sku %s: %w", skuCode, err)
	}
	_, err = i.app.RecordCount(ctx, service.RecordCountInput{CountID: countID, SKUID: sku.ID, ObservedQty: quantity, CountedAt: countedAt, Counter: counter, Note: row.Values["note"]})
	return err
}

type RepositoryCatalog struct{ app *service.App }

func NewRepositoryCatalog(app *service.App) *RepositoryCatalog { return &RepositoryCatalog{app: app} }
func (c *RepositoryCatalog) WarehouseByCode(ctx context.Context, code string) (domain.Warehouse, error) {
	items, err := c.app.Repository().ListWarehouses(ctx)
	if err != nil {
		return domain.Warehouse{}, err
	}
	for _, item := range items {
		if item.Code == code {
			return item, nil
		}
	}
	return domain.Warehouse{}, domain.ErrNotFound
}
func (c *RepositoryCatalog) SKUByCode(ctx context.Context, code string) (domain.SKU, error) {
	items, err := c.app.Repository().ListSKUs(ctx)
	if err != nil {
		return domain.SKU{}, err
	}
	for _, item := range items {
		if item.Code == code {
			return item, nil
		}
	}
	return domain.SKU{}, domain.ErrNotFound
}
