package main

import (
	"log"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("error loading .env file")
	}
}

func main() {
	if err := Server(&Application{}); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
