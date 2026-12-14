package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zekielmp/bank/internal/database"
)

type Application struct {
}

/* This is the entry point of the server application.*/
func Server(app *Application) error {
	/*Database connection string*/
	dsn := os.Getenv("DB_DSN")

	db, err := database.ConnDB(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database:%s", err.Error())
	} else {
		log.Printf("Database connected successfully")
	}
	defer db.Close()

	go func() {
		if err := database.RunMigrations(db); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
	}()

	/*Server configuration and initialization*/
	PORT := os.Getenv("PORT")
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", PORT),
		Handler: app.Routes(),
	}

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		log.Printf("Shurting down server")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			fmt.Printf("failed to shutdown server")
		}

		log.Printf("shutting down database")
	}()
	log.Printf("Bank running on Port %s", srv.Addr)
	return srv.ListenAndServe()
}
