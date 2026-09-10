package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/config"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/database"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: no .env file found, relying on environment variables")
	}
	appConfig := config.LoadConfig()
	database.ConnectDB(appConfig)
	r := routes.SetupRouter()
	routes.SetupAgentRoutes(r)
	log.Println("Server is running on port :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
