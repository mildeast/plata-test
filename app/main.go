package main

import (
	"log"
	"plata-test/db"
	"plata-test/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	storage, err := db.NewQuoteStorage()

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	defer storage.Close()

	server := gin.Default()
	service := handlers.NewQuoteService(storage)

	server.POST("/test", service.Test)

	log.Println("Server was started on 8080 port")
	if err := server.Run(":8080"); err != nil {
		log.Fatal("Server has got an error: ", err)
	}
}
