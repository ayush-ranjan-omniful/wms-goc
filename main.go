package main

import (
	"fmt"
	"wms-goc/config"
	"wms-goc/routes"
	"wms-goc/utils/db"

	"github.com/omniful/go_commons/db/sql/postgres"
	server "github.com/omniful/go_commons/http"
)

func main() {
	srv := server.InitializeServer(":8080", 0, 0, 0, true)

	routes.SetupRoutes(srv)

	db.Connect(*config.Postgres_Config, &[]postgres.DBConfig{*config.Postgres_Config})

	err := srv.StartServer("wms-goc")
	if err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
