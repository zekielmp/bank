package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/zekielmp/bank/internal/database"
)

type Application struct {
}

/* This is the entry point of the server application.*/
func Server(app *Application) error {
	/*Database connection string*/
	dsn := os.Getenv("DB_DSN")
	// dsn := "postgresql://postgres:password@localhost/agent"

	db, err := database.ConnDB(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database:%s", err.Error())
	} else {
		log.Printf("Database connected successfully")
	}

	defer db.Close()
	/*Server configuration and initialization*/
	PORT := os.Getenv("PORT")
	srv := &http.Server{
		Addr: fmt.Sprintf(":%s", PORT),
		// Handler: ,
	}
	log.Printf("Bank running on Port:%s", srv.Addr)
	return srv.ListenAndServe()
}
