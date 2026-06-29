package main

import (
	"gin-quickstart/src/api/routes"
	db "gin-quickstart/src/infra/orm/gorm"
	"github.com/joho/godotenv"
	"log"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db.SetupDatasource()
	defer db.CloseDatasource()

	routes := routes.RegisterRoutes()

	routes.Run()
}
