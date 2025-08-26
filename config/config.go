package config

import "github.com/omniful/go_commons/db/sql/postgres"

var Postgres_Config = &postgres.DBConfig{
	Host:     "localhost",
	Port:     "5432",
	Username: "wms_user",
	Password: "password",
	Dbname:   "wms_db",
}
