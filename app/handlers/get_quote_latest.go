package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type GetQuoteLatestRequest struct {
	QuoteName string `json:"quote_name" binding:"required" example:"EUR/USD"`
}

type GetQuoteLatestResponse struct {
	QuoteValue	    string    `json:"quote_value" example:"3.14159"`
	UpdateTimestamp time.Time `json:"update_timestamp" example:"2025-11-09T21:41:01.931555Z"`
}

// @BasePath /api/v1
// GetQuoteLatestRequest godoc
// @Summary Get latest quote
// @Schemes
// @Description Returns latest quote
// @Tags quotes
// @Accept json
// @Produce json
// @Param quote body GetQuoteLatestRequest true "Update quote"
// @Success 200 {object} GetQuoteLatestResponse
// @Success 400 {object} ErrorResponse
// @Success 404 {object} ErrorResponse
// @Success 500 {object} ErrorResponse
// @Router /api/v1/quotes/get/latest [post]
func (service *QuoteService) GetQuoteLatest(context *gin.Context) {
	var request GetQuoteLatestRequest

	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(
			http.StatusBadRequest,
			ErrorResponse{
				Message: "Request is invalid: " + err.Error(),
			},
		)
		return
	}

	quote, err := service.storage.SelectLatestQuote(request.QuoteName)

	if err != nil {
		log.Println("Error on getting quote by id: ", err)
		context.JSON(
			http.StatusInternalServerError,
			ErrorResponse{
				Message: "Error on getting latest quote",
			},
		)
		return
	}

	if quote == nil {
		context.JSON(
			http.StatusNotFound,
			ErrorResponse{
				Message: "Quote is unknown",
			},
		)
		return
	}
	context.JSON(http.StatusOK, GetQuoteLatestResponse{QuoteValue: quote.QuoteValue, UpdateTimestamp: quote.CreateTimestamp})
}
