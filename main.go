package main

import (
	"database/sql"
	"log"

	"github.com/Git-harshk/simplebank/api"
	db "github.com/Git-harshk/simplebank/db/sqlc"
	"github.com/Git-harshk/simplebank/util"
)

const (
	dbDriver      = "postgres"
	dbSource      = "postgresql://postgres:1234@localhost:5432/simple_bank?sslmode=disable"
	serverAddress = "0.0.0.0:8080"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	conn, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	store := db.NewStore(conn)
	server, err := api.NewServer(config, store)
	if err != nil {
		log.Fatal("cannot create server:", err)
	}

	err = server.Start(config.ServerAddress)
	if err != nil {
		log.Fatal("cannot start server:", err)
	}
}
