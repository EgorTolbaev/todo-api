package storage

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB(dsn string) {
	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	fmt.Println("Database connected")
}
