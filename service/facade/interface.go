package facade

import (
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/deity_ingestion"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/prarthana_ingestion"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/search_ingestion"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/sheet_rows"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/shlok_ingestion"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/shlok_translation"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/stotra_ingestion"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/sync"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/zoho"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/zoho_sync"
)

type Service interface {
	ShlokIngestionService() shlok_ingestion.Service
	StotraIngestionService() stotra_ingestion.Service
	PrarthanaIngestionService() prarthana_ingestion.Service
	DeityIngestionService() deity_ingestion.Service
	ZohoAuthService() zoho.Service
	SearchIngestionService() search_ingestion.Service
	ShlokTranslationService() shlok_translation.Service
	SyncService() sync.Service
	ZohoSyncService() zoho_sync.Service
	SheetRowsService() sheet_rows.Service
}
