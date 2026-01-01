package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"portfolio-api/internal/db"
	"portfolio-api/internal/handler"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
	}

	dbConn, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer dbConn.Close(nil)

	r := gin.Default()

	projectHandler := &handler.ProjectHandler{DB: dbConn}

	r.GET("/projects", projectHandler.GetProjects)

	log.Println("API running on :8080")
	r.Run(":8080")
}
