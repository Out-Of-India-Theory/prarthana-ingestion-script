package shlok_translation

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Out-Of-India-Theory/oit-go-commons/logging"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/configuration"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/entity"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/repository/ai_platform"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/zoho"
	"go.uber.org/zap"
)

const maxWorkers = 5

type ShlokTranslationService struct {
	logger                     *zap.Logger
	zohoService                zoho.Service
	aiplatformClientRepository ai_platform.ClientRepository
	config                     configuration.Configuration
}

func InitShlokTranslationService(ctx context.Context,
	zohoService zoho.Service,
	aiplatformClientRepository ai_platform.ClientRepository,
	config configuration.Configuration,
) *ShlokTranslationService {
	return &ShlokTranslationService{
		logger:                     logging.WithContext(ctx),
		zohoService:                zohoService,
		aiplatformClientRepository: aiplatformClientRepository,
		config:                     config,
	}
}

// The sheet spells it "odiya"; the AI platform only accepts "odia".
var platformLanguage = map[string]string{"odiya": "odia"}

const (
	maxAttempts        = 2
	missingTranslation = "[MISSING]"
)

func (s *ShlokTranslationService) translate(ctx context.Context, text, verseContext, lang string, promptId int) string {
	if name, ok := platformLanguage[lang]; ok {
		lang = name
	}
	texts := []string{text}
	if verseContext != "" {
		texts = []string{"Context: " + verseContext, text}
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		translations, err := s.aiplatformClientRepository.BatchTranslateText(ctx, texts, lang, promptId)
		if err != nil {
			log.Printf("Error translating to %s (attempt %d): %v", lang, attempt, err)
			continue
		}
		for _, t := range translations {
			if t.Index == len(texts)-1 && strings.TrimSpace(t.Translation) != "" {
				return t.Translation
			}
		}
	}
	return missingTranslation
}

func (s *ShlokTranslationService) GenerateShlokaTranslation(ctx context.Context, startId, endId int, verseContext string) error {
	var response entity.ShlokaSheetResponse
	err := s.zohoService.GetSheetData(ctx, "shloka", &response)
	if err != nil {
		return fmt.Errorf("failed to get sheet data: %w", err)
	}
	if len(response.Records) == 0 {
		return errors.New("no records found")
	}
	if startId < 0 || endId < 0 || startId > endId {
		return errors.New("invalid range of Id's")
	}

	languages := []string{"english", "kannada", "hindi", "telugu", "bengali", "marathi", "tamil", "gujarati", "odiya", "malayalam", "assamese", "punjabi"}
	batchSize := 5

	for batchStart := startId; batchStart <= endId; batchStart += batchSize {
		batchEnd := batchStart + batchSize - 1
		if batchEnd > endId {
			batchEnd = endId
		}

		for i := batchStart - 1; i < batchEnd && i < len(response.Records); i++ {
			record := response.Records[i]
			textSanskrit, ok := record["text_sanskrit"].(string)
			if !ok || strings.TrimSpace(textSanskrit) == "" {
				log.Printf("invalid text_sanskrit at row %d", i+1)
				continue
			}

			newRecord := []interface{}{record["ID"], record["Name (Optional)"], textSanskrit}

			var wg sync.WaitGroup
			mu := sync.Mutex{}
			texts := make(map[string]string)

			for _, lang := range languages {
				wg.Add(2)
				go func(textLang string) {
					defer wg.Done()
					translated := s.translate(ctx, textSanskrit, "", textLang, configuration.GetConfig().Prompts.TransliterationPrompt)
					mu.Lock()
					texts["text_"+textLang] = translated
					mu.Unlock()
				}(lang)

				go func(textLang string) {
					defer wg.Done()
					translated := s.translate(ctx, textSanskrit, verseContext, textLang, configuration.GetConfig().Prompts.TranslationPrompt)
					mu.Lock()
					texts["translation_"+textLang] = translated
					mu.Unlock()
				}(lang)
			}

			wg.Wait()

			for _, lang := range languages {
				newRecord = append(newRecord, texts["text_"+lang], texts["translation_"+lang])
			}

			columnIndexes := make([]int, len(newRecord))
			for j := range newRecord {
				columnIndexes[j] = j + 1
			}

			err := s.zohoService.SetSheetData(ctx, "shloka", i+2, columnIndexes, newRecord)
			if err != nil {
				return fmt.Errorf("failed to write row %d: %w", i+1, err)
			}
			time.Sleep(500 * time.Millisecond)
		}
	}
	return nil
}
