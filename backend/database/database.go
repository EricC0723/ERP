package database

import (
	"log"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/config"
	"github.com/Eric0723/Fire_Cracker_ERP/backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(cfg *config.Config) {
	var err error
	dsn := cfg.GetDSN()

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v\n", err)
	}

	log.Println("successfully connected to PostgreSQL database (simple_erp)!")
	err = DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Customer{},
		&models.Supplier{},
		&models.SalesOrder{},
		&models.SalesOrderItems{},
		&models.PurchaseOrder{},
	)
	if err != nil {
		log.Fatalf("Failed to auto-migrate database: %v\n", err)
	}
	log.Println("Database auto-migration completed successfully!")
}
