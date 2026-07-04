package main

import (
	"gin-quickstart/src/api/routes"
	db "gin-quickstart/src/infra/orm/gorm"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	datasource := db.SetupDatasource()
	defer db.CloseDatasource()

	router := routes.RegisterRoutes(datasource)

	router.Run()
}
