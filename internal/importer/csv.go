package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Table struct {
	Header []string
	Rows   []Row
}

type Row struct {
	Number int
	Values map[string]string
}

func ReadCSV(reader io.Reader, required ...string) (Table, error) {
	parser := csv.NewReader(io.LimitReader(reader, 16<<20))
	parser.FieldsPerRecord = -1
	parser.ReuseRecord = false
	parser.TrimLeadingSpace = true
	header, err := parser.Read()
	if errors.Is(err, io.EOF) {
		return Table{}, fmt.Errorf("csv is empty")
	}
	if err != nil {
		return Table{}, fmt.Errorf("read csv header: %w", err)
	}
	index := map[string]int{}
	for i, value := range header {
		name := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(value, "\ufeff")))
		if name == "" {
			return Table{}, fmt.Errorf("header column %d is empty", i+1)
		}
		if _, exists := index[name]; exists {
			return Table{}, fmt.Errorf("duplicate header %q", name)
		}
		header[i], index[name] = name, i
	}
	for _, name := range required {
		if _, ok := index[name]; !ok {
			return Table{}, fmt.Errorf("missing required column %q", name)
		}
	}
	result := Table{Header: header, Rows: []Row{}}
	for number := 2; ; number++ {
		record, err := parser.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Table{}, fmt.Errorf("read csv row %d: %w", number, err)
		}
		if len(record) != len(header) {
			return Table{}, fmt.Errorf("row %d has %d fields, expected %d", number, len(record), len(header))
		}
		values, empty := map[string]string{}, true
		for i, value := range record {
			value = strings.TrimSpace(value)
			values[header[i]] = value
			if value != "" {
				empty = false
			}
		}
		if !empty {
			result.Rows = append(result.Rows, Row{Number: number, Values: values})
		}
	}
	return result, nil
}

func (r Row) Required(name string) (string, error) {
	value := strings.TrimSpace(r.Values[name])
	if value == "" {
		return "", fmt.Errorf("row %d column %s is required", r.Number, name)
	}
	return value, nil
}

type RowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}
type Result struct {
	Processed int        `json:"processed"`
	Succeeded int        `json:"succeeded"`
	Failed    int        `json:"failed"`
	Errors    []RowError `json:"errors"`
}

func (r *Result) AddSuccess() { r.Processed++; r.Succeeded++ }
func (r *Result) AddError(row int, err error) {
	r.Processed++
	r.Failed++
	r.Errors = append(r.Errors, RowError{Row: row, Message: err.Error()})
}
func (r Result) Error() error {
	if r.Failed == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d rows failed", r.Failed, r.Processed)
}
