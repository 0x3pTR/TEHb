package dbconfig

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "github.com/lib/pq"
)

func ConnectDB(databaseURL string) *sql.DB {

	if !strings.Contains(databaseURL, "sslmode=") {
		if strings.Contains(databaseURL, "?") {
			databaseURL += "&sslmode=disable"
		} else {
			databaseURL += "?sslmode=disable"
		}
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to db", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	fmt.Println("Connected to db")

	return db
}
