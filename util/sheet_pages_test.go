package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func pages(total int, ignorePaging bool) func(start, count int) ([]byte, error) {
	return func(start, count int) ([]byte, error) {
		if ignorePaging {
			start = 1
		}
		rows := []string{}
		for i := start; i < start+count && i <= total; i++ {
			rows = append(rows, fmt.Sprintf(`{"row_index":%d,"ID":%d}`, i+1, i))
		}
		return []byte(`{"records":[` + strings.Join(rows, ",") + `]}`), nil
	}
}

func TestReadSheetPages(t *testing.T) {
	for _, total := range []int{10, 25, 30} {
		body, err := ReadSheetPages(10, pages(total, false))
		if err != nil {
			t.Fatalf("total %d: %v", total, err)
		}
		var got struct {
			Records []map[string]int `json:"records"`
		}
		if err := json.Unmarshal(body, &got); err != nil || len(got.Records) != total || got.Records[total-1]["ID"] != total {
			t.Fatalf("total %d: got %d records, err %v", total, len(got.Records), err)
		}
	}
}

func TestReadSheetPagesRejectsBadPages(t *testing.T) {
	tests := map[string]func(start, count int) ([]byte, error){
		"paging ignored":   pages(25, true),
		"short first page": pages(4, false),
		"empty body":       func(int, int) ([]byte, error) { return nil, nil },
		"fetch error":      func(int, int) ([]byte, error) { return nil, errors.New("boom") },
	}
	for name, fetch := range tests {
		if _, err := ReadSheetPages(10, fetch); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
