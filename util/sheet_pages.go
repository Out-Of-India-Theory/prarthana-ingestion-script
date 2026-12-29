package util

import (
	"encoding/json"
	"fmt"
)

type sheetPage struct {
	Records []json.RawMessage `json:"records"`
}

// ReadSheetPages joins a worksheet read page by page into one {"records": [...]} document.
func ReadSheetPages(pageSize int, fetch func(start, count int) ([]byte, error)) ([]byte, error) {
	var all []json.RawMessage
	lastRow := 0
	for {
		body, err := fetch(len(all)+1, pageSize)
		if err != nil {
			return nil, err
		}
		var page sheetPage
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("failed to parse page starting at record %d: %w", len(all)+1, err)
		}
		// A short first page means the page size was not honoured, so the end cannot be trusted.
		if len(all) == 0 && len(page.Records) != pageSize {
			return nil, fmt.Errorf("expected %d records in the first page, got %d", pageSize, len(page.Records))
		}
		for _, record := range page.Records {
			var row struct {
				RowIndex int `json:"row_index"`
			}
			if err := json.Unmarshal(record, &row); err != nil {
				return nil, fmt.Errorf("failed to read row_index: %w", err)
			}
			if row.RowIndex <= lastRow {
				return nil, fmt.Errorf("row %d was returned after row %d", row.RowIndex, lastRow)
			}
			lastRow = row.RowIndex
		}
		all = append(all, page.Records...)
		if len(page.Records) < pageSize {
			return json.Marshal(sheetPage{Records: all})
		}
	}
}
