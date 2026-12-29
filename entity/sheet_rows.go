package entity

type AddSheetRowsRequest struct {
	Worksheet string                   `json:"worksheet" binding:"required"`
	Rows      []map[string]interface{} `json:"rows" binding:"required,min=1,max=200"`
	DryRun    bool                     `json:"dry_run"`
}

type AddSheetRowsResult struct {
	Worksheet     string `json:"worksheet"`
	DryRun        bool   `json:"dry_run"`
	RowCount      int    `json:"row_count"`
	PreviousMaxID int    `json:"previous_max_id"`
	StartRow      int    `json:"start_row,omitempty"`
	EndRow        int    `json:"end_row,omitempty"`
}
