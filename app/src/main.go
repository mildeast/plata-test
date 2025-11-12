package main

import (
	"log"
	"plata-test/clients/currencyratesclient"
	"plata-test/db"
	_ "plata-test/docs"
	"plata-test/handlers"
	"plata-test/workers"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
)

func main() {
	storage, err := db.NewQuoteStorage()

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer storage.Close()

	workerContext := workers.NewWorkerContext(
		storage, currencyratesclient.NewCurrencyRatesHttpClient(),
	)
	defer workerContext.Close()

	server := gin.Default()
	service := handlers.NewQuoteService(storage)
	server.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	apiV1 := server.Group("/api/v1")
	{
		quotes := apiV1.Group("/quotes")
		{
			quotes.POST("/update", service.UpdateQuote)
			quotes.POST("/get/by_update_id", service.GetQuoteByUpdateId)
			quotes.POST("/get/latest", service.GetQuoteLatest)
		}
	}

	log.Println("Server was started on 8080 port")
	go workerContext.LaunchQuoteUpdaterTask()
	if err := server.Run(":8080"); err != nil {
		log.Fatal("Server has got an error: ", err)
	}
}
