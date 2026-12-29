package facade

import (
	"context"
	"github.com/Out-Of-India-Theory/oit-go-commons/logging"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/configuration"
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
	"go.uber.org/zap"
)

type FacadeService struct {
	logger                    *zap.Logger
	configuration             *configuration.Configuration
	shlokIngestionService     shlok_ingestion.Service
	stotraIngestionService    stotra_ingestion.Service
	prarthanaIngestionService prarthana_ingestion.Service
	deityIngestionService     deity_ingestion.Service
	zohoAuthService           zoho.Service
	searchIngestionService    search_ingestion.Service
	shlokTranslationService   shlok_translation.Service
	syncService               sync.Service
	zohoSyncService           zoho_sync.Service
	sheetRowsService          sheet_rows.Service
}

func InitFacadeService(
	ctx context.Context,
	configuration *configuration.Configuration,
	shlokIngestionService shlok_ingestion.Service,
	stotraIngestionService stotra_ingestion.Service,
	prarthanaIngestionService prarthana_ingestion.Service,
	deityIngestionService deity_ingestion.Service,
	zohoAuthService zoho.Service,
	searchIngestionService search_ingestion.Service,
	shlokTranslationService shlok_translation.Service,
	syncService sync.Service,
	zohoSyncService zoho_sync.Service,
	sheetRowsService sheet_rows.Service,
) *FacadeService {
	return &FacadeService{
		logger:                    logging.WithContext(ctx),
		configuration:             configuration,
		shlokIngestionService:     shlokIngestionService,
		stotraIngestionService:    stotraIngestionService,
		prarthanaIngestionService: prarthanaIngestionService,
		deityIngestionService:     deityIngestionService,
		zohoAuthService:           zohoAuthService,
		searchIngestionService:    searchIngestionService,
		shlokTranslationService:   shlokTranslationService,
		syncService:               syncService,
		zohoSyncService:           zohoSyncService,
		sheetRowsService:          sheetRowsService,
	}
}

func (s *FacadeService) ShlokIngestionService() shlok_ingestion.Service {
	return s.shlokIngestionService
}

func (s *FacadeService) StotraIngestionService() stotra_ingestion.Service {
	return s.stotraIngestionService
}

func (s *FacadeService) PrarthanaIngestionService() prarthana_ingestion.Service {
	return s.prarthanaIngestionService
}

func (s *FacadeService) DeityIngestionService() deity_ingestion.Service {
	return s.deityIngestionService
}

func (s *FacadeService) ZohoAuthService() zoho.Service {
	return s.zohoAuthService
}

func (s *FacadeService) SearchIngestionService() search_ingestion.Service {
	return s.searchIngestionService
}

func (s *FacadeService) ShlokTranslationService() shlok_translation.Service {
	return s.shlokTranslationService
}

func (s *FacadeService) SyncService() sync.Service {
	return s.syncService
}

func (s *FacadeService) ZohoSyncService() zoho_sync.Service {
	return s.zohoSyncService
}

func (s *FacadeService) SheetRowsService() sheet_rows.Service {
	return s.sheetRowsService
}
