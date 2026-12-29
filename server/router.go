package server

import (
	"context"
	"github.com/Out-Of-India-Theory/oit-go-commons/app"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/configuration"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/controller/ingestion"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/middleware"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/facade"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/zoho"
	"github.com/gin-gonic/gin"
	"net/http"
)

func registerRoutes(ctx context.Context, app *app.App, service facade.Service, configuration *configuration.Configuration) {
	basePath := app.Engine.Group("ingestion/prarthana")
	app.Engine.GET("/health-check", ingestion.HealthCheck)
	authRepo := zoho.InitZohoService(ctx, configuration, &http.Client{})
	am := middleware.InitAuthMiddleware(configuration, authRepo)
	//prarthana-script
	{
		prarthanaIngestionController := ingestion.InitIngestionController(ctx, service, configuration)
		prarthanaIngestionV1 := basePath.Group("v1")
		prarthanaIngestionV1.POST("/shloks", am.ZohoAuthMiddleware(), prarthanaIngestionController.ShlokIngestion)
		prarthanaIngestionV1.POST("/stotras", am.ZohoAuthMiddleware(), prarthanaIngestionController.StotraIngestion)
		prarthanaIngestionV1.POST("/prarthanas", am.ZohoAuthMiddleware(), prarthanaIngestionController.PrarthanaIngestion)
		prarthanaIngestionV1.POST("/deities", am.ZohoAuthMiddleware(), prarthanaIngestionController.DeityIngestion)
		prarthanaIngestionV1.GET("/deities-search", prarthanaIngestionController.DeitySearchIngestion)
		prarthanaIngestionV1.GET("/prarthanas-search", prarthanaIngestionController.PrarthanaSearchIngestion)
		prarthanaIngestionV1.GET("/pooja-search", prarthanaIngestionController.PoojaSearchIngestion)
		prarthanaIngestionV1.POST("/shlokas-translation", am.ZohoAuthMiddleware(), prarthanaIngestionController.ShlokTranslationGeneration)
		prarthanaIngestionV1.POST("/sync/prarthanas", am.ZohoAuthMiddleware(), prarthanaIngestionController.SyncPrarthanas)
		prarthanaIngestionV1.POST("/sync/stotras", am.ZohoAuthMiddleware(), prarthanaIngestionController.SyncStotras)
		prarthanaIngestionV1.POST("/sync/shloks", am.ZohoAuthMiddleware(), prarthanaIngestionController.SyncShloks)
		prarthanaIngestionV1.POST("/sheet/rows", am.ZohoAuthMiddleware(), prarthanaIngestionController.AddSheetRows)
		prarthanaIngestionV1.POST("/zoho-sync/prarthana/:id", prarthanaIngestionController.SyncPrarthanaToSheet)
	}
	app.Engine.LoadHTMLGlob("ingestion/*.html")
	app.Engine.GET("/ingestion/prarthana/prarthana.html", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", configuration.UIConfig)
	})
}
