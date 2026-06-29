package db

import (
	"fmt"
	"gin-quickstart/src/infra/orm/gorm/entities"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var databaseInstance *gorm.DB

func SetupDatasource() *gorm.DB {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		fmt.Println("🛑 Error Connecting to Database")
	}

	fmt.Println("🚀 Executing migrations")
	if err := db.AutoMigrate(&entities.UrlEntity{}); err != nil {
		fmt.Printf("🛑 Failed to generate entities on database")
	}
	fmt.Println("🚀 Migrations executed successfully")

	databaseInstance = db

	fmt.Println("🚀 Database connected")
	return databaseInstance
}

func CloseDatasource() {
	db, err := databaseInstance.DB()
	if err != nil {
		fmt.Printf("🛑 Error fetching database instance")
	}

	if err := db.Close(); err != nil {
		fmt.Printf("🛑 Error Closing Connection with Database")
	}

	fmt.Println("🚀 Database Disconnected")
}
