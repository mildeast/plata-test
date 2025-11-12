package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type GetQuoteByUpdateIdRequest struct {
	UpdateId string `json:"update_id" binding:"required" example:"fc63d277-5af8-4dc7-af2f-39d65234be1e"`
}

type GetQuoteByUpdateIdResponse struct {
	QuoteValue	    string    `json:"quote_value" example:"3.14159"`
	UpdateTimestamp time.Time `json:"update_timestamp" example:"2025-11-09T21:41:01.931555"`
}

// @BasePath /api/v1
// GetQuoteByUpdateId godoc
// @Summary Get quote by update id
// @Schemes
// @Description Returns quote by update id
// @Tags quotes
// @Accept json
// @Produce json
// @Param quote body GetQuoteByUpdateIdRequest true "Get quote by update id"
// @Success 200 {object} GetQuoteByUpdateIdResponse
// @Success 400 {object} ErrorResponse
// @Success 404 {object} ErrorResponse
// @Success 500 {object} ErrorResponse
// @Router /api/v1/quotes/get/by_update_id [post]
func (service *QuoteService) GetQuoteByUpdateId(context *gin.Context) {
	var request GetQuoteByUpdateIdRequest

	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(
			http.StatusBadRequest,
			ErrorResponse{
				Message: "Request is invalid: " + err.Error(),
			},
		)
		return
	}

	quote, err := service.storage.SelectExternalQuoteByUpdateId(request.UpdateId)

	if err != nil {
		log.Println("Error on getting quote by id: ", err)
		context.JSON(
			http.StatusInternalServerError,
			ErrorResponse{
				Message: "Error on getting quote by id",
			},
		)
		return
	}

	if quote == nil {
		context.JSON(
			http.StatusNotFound,
			ErrorResponse{
				Message: "Update is not ready",
			},
		)
		return
	}
	context.JSON(http.StatusOK, GetQuoteByUpdateIdResponse{QuoteValue: quote.QuoteValue, UpdateTimestamp: quote.CreateTimestamp})
}
