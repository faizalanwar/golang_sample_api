package main

import (
	"database/sql"
	"fmt"
	"log"

	go_ora "github.com/sijms/go-ora/v2"
)

var db *sql.DB

func connectDatabase() {
	connStr := go_ora.BuildUrl("127.0.0.1", 1521, "XE", "db_aa", "admin2021", nil)

	var err error
	db, err = sql.Open("oracle", connStr)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		fmt.Printf("WARNING: Database ping failed: %v\n", err)
		return
	}
	log.Println("connected")
}
