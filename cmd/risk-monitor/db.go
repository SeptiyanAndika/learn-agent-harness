package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func openDB() *sql.DB {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(1) // PGlite runs one query at a time; remove this on a real server
	return db
}
