package sheet_rows

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/entity"
	"go.uber.org/zap"
)

type fakeZoho struct {
	tabs   map[string][]map[string]interface{}
	adds   int
	addErr error
	drop   bool
}

func (f *fakeZoho) GetSheetData(_ context.Context, tab string, response interface{}) error {
	raw, err := json.Marshal(map[string]interface{}{"records": f.tabs[tab]})
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, response)
}
func (f *fakeZoho) AddSheetRows(_ context.Context, tab string, rows []map[string]interface{}) error {
	f.adds++
	if f.addErr != nil || f.drop {
		return f.addErr
	}
	for _, row := range rows {
		record := map[string]interface{}{"row_index": len(f.tabs[tab]) + 2}
		for k, v := range row {
			record[k] = v
		}
		f.tabs[tab] = append(f.tabs[tab], record)
	}
	return nil
}

func newFake() *fakeZoho {
	return &fakeZoho{tabs: map[string][]map[string]interface{}{
		"shloka": {{"row_index": 2, "ID": 1, "text_sanskrit": "a", "Name (Optional)": ""}},
		"stotra": {{"row_index": 2, "ID": 7, "Name (Optional) (Default)": "Old", "Shloka ID (Comma separated - Ordered)": 1, "Audio Available": "TRUE"}},
	}}
}

func shloka(id interface{}) map[string]interface{} {
	return map[string]interface{}{"ID": id, "text_sanskrit": "श्लोक"}
}

func stotra(name, shlokas string) map[string]interface{} {
	return map[string]interface{}{"ID": 8.0, "Name (Optional) (Default)": name,
		"Shloka ID (Comma separated - Ordered)": shlokas, "Audio Available": true}
}

func TestAddRows(t *testing.T) {
	tests := []struct {
		name    string
		tab     string
		rows    []map[string]interface{}
		dryRun  bool
		invalid string
		start   int
		end     int
	}{
		{name: "appends in order", tab: "shloka", rows: []map[string]interface{}{shloka(2.0), shloka(3.0)}, start: 3, end: 4},
		{name: "dry run writes nothing", tab: "shloka", rows: []map[string]interface{}{shloka(2.0)}, dryRun: true},
		{name: "valid reference", tab: "stotra", rows: []map[string]interface{}{stotra("New Stotra", "1")}, start: 3, end: 3},
		{name: "retry is rejected", tab: "shloka", rows: []map[string]interface{}{shloka(1.0)}, invalid: "already exists"},
		{name: "gap in ids", tab: "shloka", rows: []map[string]interface{}{shloka(5.0)}, invalid: "must be 2"},
		{name: "text id", tab: "shloka", rows: []map[string]interface{}{shloka("2")}, invalid: "whole number"},
		{name: "blank required cell", tab: "shloka", rows: []map[string]interface{}{{"ID": 2.0, "text_sanskrit": " "}}, invalid: "is required"},
		{name: "unknown column", tab: "shloka", rows: []map[string]interface{}{{"ID": 2.0, "text_sanskrit": "a", "typo": "x"}}, invalid: "unknown column"},
		{name: "bad second row blocks all", tab: "shloka", rows: []map[string]interface{}{shloka(2.0), shloka(2.0)}, invalid: "must be 3"},
		{name: "missing reference", tab: "stotra", rows: []map[string]interface{}{stotra("New", "1, 99")}, invalid: `"99"`},
		{name: "empty reference list", tab: "stotra", rows: []map[string]interface{}{stotra("New", ",")}, invalid: "is required"},
		{name: "special characters", tab: "stotra", rows: []map[string]interface{}{stotra("New!", "1")}, invalid: "special characters"},
		{name: "tab not allowed", tab: "Sheet2", rows: []map[string]interface{}{shloka(2.0)}, invalid: "cannot be added"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			s := &SheetRowsService{logger: zap.NewNop(), zohoService: fake}
			result, err := s.AddRows(context.Background(), entity.AddSheetRowsRequest{Worksheet: tt.tab, Rows: tt.rows, DryRun: tt.dryRun})
			if tt.invalid != "" {
				if !errors.Is(err, ErrInvalidRows) || !strings.Contains(err.Error(), tt.invalid) {
					t.Fatalf("want invalid %q, got %v", tt.invalid, err)
				}
				if fake.adds != 0 {
					t.Fatal("rejected request wrote to the sheet")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.dryRun && fake.adds != 0 {
				t.Fatal("dry run wrote to the sheet")
			}
			if result.StartRow != tt.start || result.EndRow != tt.end {
				t.Fatalf("rows %d-%d, want %d-%d", result.StartRow, result.EndRow, tt.start, tt.end)
			}
		})
	}
}

func TestAddRowsReportsFailedWrites(t *testing.T) {
	for name, fake := range map[string]*fakeZoho{
		"zoho error":    {tabs: newFake().tabs, addErr: errors.New("boom")},
		"silently lost": {tabs: newFake().tabs, drop: true},
	} {
		t.Run(name, func(t *testing.T) {
			s := &SheetRowsService{logger: zap.NewNop(), zohoService: fake}
			_, err := s.AddRows(context.Background(), entity.AddSheetRowsRequest{Worksheet: "shloka", Rows: []map[string]interface{}{shloka(2.0)}})
			if err == nil || errors.Is(err, ErrInvalidRows) {
				t.Fatalf("want a write error, got %v", err)
			}
		})
	}
}
