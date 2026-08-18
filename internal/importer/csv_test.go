package importer

import (
	"strings"
	"testing"
)

func TestReadCSVNormalizesHeaderAndSkipsBlankRows(t *testing.T) {
	table, err := ReadCSV(strings.NewReader("\ufeffSKU_CODE, quantity\nA-1,3\n,\n"), "sku_code", "quantity")
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 1 || table.Rows[0].Values["sku_code"] != "A-1" {
		t.Fatalf("table=%+v", table)
	}
}

func TestReadCSVRejectsDuplicateHeaders(t *testing.T) {
	if _, err := ReadCSV(strings.NewReader("sku_code,SKU_CODE\nA,B\n"), "sku_code"); err == nil {
		t.Fatal("expected duplicate header error")
	}
}
