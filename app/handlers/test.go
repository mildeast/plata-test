package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (service *QuoteService) Test(context *gin.Context) {
	quotes, err := service.storage.SelectAllQuotes()

	if err != nil {
		log.Printf("Error getting quotes: %v", err)
		context.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
	context.JSON(http.StatusOK, map[string]any{"quotes": quotes})
}
