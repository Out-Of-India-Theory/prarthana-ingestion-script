package sheet_rows

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/Out-Of-India-Theory/oit-go-commons/logging"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/entity"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/util"
	"go.uber.org/zap"
)

// ErrInvalidRows marks a request that was rejected before anything was written.
var ErrInvalidRows = errors.New("invalid sheet rows")

type sheetClient interface {
	GetSheetData(ctx context.Context, sheetName string, response interface{}) error
	AddSheetRows(ctx context.Context, sheetName string, rows []map[string]interface{}) error
}

type reference struct {
	column    string
	worksheet string
}

type worksheetRule struct {
	idColumn   string
	required   []string
	nameColumn string
	nameRegex  *regexp.Regexp
	references []reference
}

// rules lists the only tabs that can be appended to and what ingestion needs in each row.
var rules = map[string]worksheetRule{
	"shloka": {
		idColumn: "ID",
		required: []string{"text_sanskrit"},
	},
	"stotra": {
		idColumn:   "ID",
		required:   []string{"Name (Optional) (Default)", "Shloka ID (Comma separated - Ordered)", "Audio Available"},
		nameColumn: "Name (Optional) (Default)",
		nameRegex:  regexp.MustCompile(`^[a-zA-Z0-9\s\-]+$`),
		references: []reference{{"Shloka ID (Comma separated - Ordered)", "shloka"}},
	},
	"adhyaya": {
		idColumn: "ID",
		required: []string{"Name (Mandatory) Default", "Name (Mandatory) Hindi", "Name (Mandatory) Kannada",
			"Name (Mandatory) Tamil", "Name (Mandatory) Telugu", "Name (Mandatory) Gujarati",
			"Stotra ID (Comma separated - Ordered)"},
		references: []reference{{"Stotra ID (Comma separated - Ordered)", "stotra"}},
	},
	"prarthana variant": {
		idColumn: "ID",
		required: []string{"Adhyaya ID (Comma separated - Ordered)", "Audio Url Filename", "Audio Available",
			"Display variant name(default)", "Display variant name(hi)", "Display variant name(kn)",
			"Display variant name(mr)", "Display variant name(ta)", "Display variant name(te)", "Display variant name(gu)"},
		references: []reference{{"Adhyaya ID (Comma separated - Ordered)", "adhyaya"}},
	},
	"prarthanas": {
		idColumn: "ID",
		required: []string{"Name (Mandatory) (Default)", "Album Art File Name", "Audio Available",
			"Prarthana Variant ID", "Template Number Int", "Short Description (Default)"},
		nameColumn: "Name (Mandatory) (Default)",
		nameRegex:  regexp.MustCompile(`^[a-zA-Z0-9\s\-()]+$`),
		references: []reference{{"Prarthana Variant ID", "prarthana variant"}},
	},
	"deity to prarthana mapping": {
		idColumn:   "Sl No",
		required:   []string{"Diety ID", "Prarthana ID"},
		references: []reference{{"Diety ID", "deities"}, {"Prarthana ID", "prarthanas"}},
	},
}

type SheetRowsService struct {
	logger      *zap.Logger
	zohoService sheetClient
	mu          sync.Mutex
}

func InitSheetRowsService(ctx context.Context, zohoService sheetClient) *SheetRowsService {
	return &SheetRowsService{
		logger:      logging.WithContext(ctx),
		zohoService: zohoService,
	}
}

// AddRows validates every row, appends them all, then re-reads the tab to confirm they landed.
func (s *SheetRowsService) AddRows(ctx context.Context, request entity.AddSheetRowsRequest) (*entity.AddSheetRowsResult, error) {
	rule, ok := rules[request.Worksheet]
	if !ok {
		return nil, fmt.Errorf("%w: rows cannot be added to worksheet %q", ErrInvalidRows, request.Worksheet)
	}

	// One append at a time, so two requests cannot both pass the duplicate-ID check.
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := s.fetch(ctx, request.Worksheet)
	if err != nil {
		return nil, err
	}
	existing, maxID := collectIDs(records, rule.idColumn)

	referenced := make(map[string]map[int]bool, len(rule.references))
	for _, ref := range rule.references {
		parents, err := s.fetch(ctx, ref.worksheet)
		if err != nil {
			return nil, err
		}
		referenced[ref.worksheet], _ = collectIDs(parents, "ID")
	}

	newIDs, err := validateRows(request.Rows, rule, records[0], existing, maxID, referenced)
	if err != nil {
		return nil, fmt.Errorf("%w: worksheet %q: %s", ErrInvalidRows, request.Worksheet, err.Error())
	}

	result := &entity.AddSheetRowsResult{
		Worksheet:     request.Worksheet,
		DryRun:        request.DryRun,
		RowCount:      len(request.Rows),
		PreviousMaxID: maxID,
	}
	if request.DryRun {
		return result, nil
	}

	if err := s.zohoService.AddSheetRows(ctx, request.Worksheet, request.Rows); err != nil {
		return nil, fmt.Errorf("AddRows: %w", err)
	}

	records, err = s.fetch(ctx, request.Worksheet)
	if err != nil {
		return nil, fmt.Errorf("AddRows: rows were sent but could not be verified: %w", err)
	}
	result.StartRow, result.EndRow, err = locateRows(records, rule.idColumn, newIDs)
	if err != nil {
		return nil, fmt.Errorf("AddRows: rows were sent but could not be verified: %w", err)
	}
	s.logger.Info("added sheet rows", zap.String("worksheet", request.Worksheet),
		zap.Int("start_row", result.StartRow), zap.Int("end_row", result.EndRow))
	return result, nil
}

func (s *SheetRowsService) fetch(ctx context.Context, worksheet string) ([]map[string]interface{}, error) {
	var response entity.ShlokaSheetResponse
	if err := s.zohoService.GetSheetData(ctx, worksheet, &response); err != nil {
		return nil, fmt.Errorf("failed to read worksheet %q: %w", worksheet, err)
	}
	if len(response.Records) == 0 {
		return nil, fmt.Errorf("no records found in worksheet %q", worksheet)
	}
	return response.Records, nil
}

func validateRows(rows []map[string]interface{}, rule worksheetRule, sample map[string]interface{},
	existing map[int]bool, maxID int, referenced map[string]map[int]bool) ([]int, error) {
	ids := make([]int, 0, len(rows))
	for i, row := range rows {
		for column := range row {
			if _, ok := sample[column]; !ok || column == "row_index" {
				return nil, fmt.Errorf("row %d: unknown column %q", i+1, column)
			}
		}
		id, ok := toID(row[rule.idColumn])
		if !ok {
			return nil, fmt.Errorf("row %d: %q must be a positive whole number", i+1, rule.idColumn)
		}
		if existing[id] {
			return nil, fmt.Errorf("row %d: %q %d already exists", i+1, rule.idColumn, id)
		}
		// Contiguous IDs keep shloka IDs aligned with row numbers, which translation relies on.
		if id != maxID+1+i {
			return nil, fmt.Errorf("row %d: %q must be %d, got %d", i+1, rule.idColumn, maxID+1+i, id)
		}
		for _, column := range rule.required {
			if cellText(row[column]) == "" {
				return nil, fmt.Errorf("row %d: %q is required", i+1, column)
			}
		}
		if rule.nameRegex != nil && !rule.nameRegex.MatchString(cellText(row[rule.nameColumn])) {
			return nil, fmt.Errorf("row %d: %q contains special characters", i+1, rule.nameColumn)
		}
		for _, ref := range rule.references {
			parts := util.GetSplittedString(cellText(row[ref.column]))
			if len(parts) == 0 {
				return nil, fmt.Errorf("row %d: %q is required", i+1, ref.column)
			}
			for _, part := range parts {
				refID, err := strconv.Atoi(part)
				if err != nil || !referenced[ref.worksheet][refID] {
					return nil, fmt.Errorf("row %d: %q refers to %q, which is not in worksheet %q", i+1, ref.column, part, ref.worksheet)
				}
			}
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func collectIDs(records []map[string]interface{}, column string) (map[int]bool, int) {
	ids := make(map[int]bool, len(records))
	maxID := 0
	for _, record := range records {
		if id, ok := toID(record[column]); ok {
			ids[id] = true
			if id > maxID {
				maxID = id
			}
		}
	}
	return ids, maxID
}

func locateRows(records []map[string]interface{}, column string, ids []int) (int, int, error) {
	rowByID := make(map[int]int, len(records))
	for _, record := range records {
		id, ok := toID(record[column])
		row, rowOK := toID(record["row_index"])
		if !ok || !rowOK {
			continue
		}
		if _, dup := rowByID[id]; dup {
			return 0, 0, fmt.Errorf("%q %d appears more than once", column, id)
		}
		rowByID[id] = row
	}
	start := rowByID[ids[0]]
	for i, id := range ids {
		if row, ok := rowByID[id]; !ok || row != start+i {
			return 0, 0, fmt.Errorf("%q %d is not where it was expected", column, id)
		}
	}
	return start, start + len(ids) - 1, nil
}

func toID(value interface{}) (int, bool) {
	number, ok := value.(float64)
	if !ok || number < 1 || number != math.Trunc(number) {
		return 0, false
	}
	return int(number), true
}

func cellText(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
}
