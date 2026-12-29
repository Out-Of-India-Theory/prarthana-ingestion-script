package sheet_rows

import (
	"context"

	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/entity"
)

type Service interface {
	AddRows(ctx context.Context, request entity.AddSheetRowsRequest) (*entity.AddSheetRowsResult, error)
}
