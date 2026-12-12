package main

import "net/http"

type Application struct {
}

/* This is the entry point of the server application.*/
func Server() {
	srv := &http.Server{
		Addr: ":8080",
		// Handler: ,
	}

	srv.ListenAndServe()
}
