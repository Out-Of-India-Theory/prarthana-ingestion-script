package ingestion

import (
	"errors"
	"net/http"

	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/entity"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/service/sheet_rows"
	"github.com/Out-Of-India-Theory/prarthana-ingestion-script/util"
	"github.com/gin-gonic/gin"
)

func (con *Controller) AddSheetRows(c *gin.Context) {
	ctx := util.SetZohoAccessTokenInContext(c.Request.Context(), c.Request.Header.Get("zoho-access-token"))
	var request entity.AddSheetRowsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Invalid request payload: " + err.Error(),
		})
		return
	}
	result, err := con.service.SheetRowsService().AddRows(ctx, request)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, sheet_rows.ErrInvalidRows) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{
			"status":  status,
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Successful",
		"data":    result,
	})
}
