package handlers

import (
	"log"
	"net/http"
	"plata-test/db"
	"plata-test/tools"

	"github.com/gin-gonic/gin"
)

type UpdateQuoteRequest struct {
	QuoteName string `json:"quote_name" binding:"required" example:"EUR/USD"`
}

type UpdateQuoteResponse struct {
	UpdateId string `json:"update_id" example:"fc63d277-5af8-4dc7-af2f-39d65234be1e"`
}

// @BasePath /api/v1
// UpdateQuote godoc
// @Summary Update a quote
// @Schemes
// @Description Do update a quote
// @Tags quotes
// @Accept json
// @Produce json
// @Param quote body UpdateQuoteRequest true "Update quote"
// @Param X-Idempotency-Token header string true "Idempotency token"
// @Success 200 {object} UpdateQuoteResponse
// @Success 400 {object} ErrorResponse
// @Success 500 {object} ErrorResponse
// @Router /api/v1/quotes/update [post]
func (service *QuoteService) UpdateQuote(context *gin.Context) {
	var request UpdateQuoteRequest

	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(
			http.StatusBadRequest,
			ErrorResponse{
				Message: "Request is invalid: " + err.Error(),
			},
		)
		return
	}
	idempotencyToken := context.GetHeader("X-Idempotency-Token")

	if _, _, err := tools.SplitCurrencyQuote(request.QuoteName); err != nil {
		context.JSON(
			http.StatusBadRequest,
			ErrorResponse{
				Message: "Invalid quote",
			},
		)
		return
	}

	updateId, err := service.storage.InsertQuoteUpdate(request.QuoteName, idempotencyToken, db.External)

	if err != nil {
		log.Println("Error on updating quote: ", err)
		context.JSON(
			http.StatusInternalServerError,
			ErrorResponse{
				Message: "Error on updating quote",
			},
		)
		return
	}
	if updateId == "" {
		context.JSON(
			http.StatusConflict,
			ErrorResponse{
				Message: "Idempotency token conflict",
			},
		)
		return
	}
	context.JSON(http.StatusOK, UpdateQuoteResponse{UpdateId: updateId})
}
