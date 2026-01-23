package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/0x3pTR/goProject/dbconfig"
	"github.com/0x3pTR/goProject/internal/handlers"
	"github.com/0x3pTR/goProject/internal/routes"
	"github.com/0x3pTR/goProject/internal/store"
	"github.com/0x3pTR/goProject/serverconfig"
)

func main() {

	config, err := serverconfig.LoadConfig()
	if err != nil {
		log.Fatalf("Falied to load config %v", err)
	}

	// connect to db
	db := dbconfig.ConnectDB(config.DatabaseURL)
	defer db.Close()

	queries := store.New(db)

	// create a new handler
	handler := handlers.NewHandlers(db, queries)

	// set up the HTTP server
	mux := http.NewServeMux()

	// set up routes
	routes.SetupRoutes(mux, handler)
	// set up instance
	serverAddr := fmt.Sprintf(":%s", config.ServerPort)

	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}

	fmt.Printf("Server is up and running on PORT %s\n", serverAddr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
