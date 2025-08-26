package db

import (
	"context"
	"fmt"
	"log"
	"wms-goc/internals/models"

	"github.com/omniful/go_commons/db/sql/postgres"
	"gorm.io/gorm"
)

var ctx context.Context
var instance *gorm.DB

func Connect(masterConfig postgres.DBConfig, slaveConfig *[]postgres.DBConfig) {
	conn := postgres.InitializeDBInstance(masterConfig, slaveConfig)
	ctx = context.Background()

	instance = conn.GetMasterDB(ctx)

	if instance != nil {
		fmt.Println("Database connected")
		runMigrations(instance)
	} else {
		log.Fatal("Database connection failed")
	}
}

func GetDB() *gorm.DB {
	return instance
}

func GetContext() context.Context {
	return ctx
}

func runMigrations(db *gorm.DB) {
	models := []interface{}{
		&models.Hub{},
		&models.SKU{},
		&models.Inventory{},
	}

	if err := instance.AutoMigrate(models...); err != nil {
		log.Fatalf("Database migration error: %v", err)
	}
}
