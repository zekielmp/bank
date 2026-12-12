package main

import (
	"encoding/json"
	"net/http"
)

func (a *Application) Routes() *http.ServeMux {
	route := http.NewServeMux()
	route.HandleFunc("GET /ping", a.healthCheck)
	return route
}

func (a *Application) healthCheck(w http.ResponseWriter, r *http.Request) {

	res := map[string]string{
		"Author":     "Giwa Ezekiel",
		"Github_url": "https://github.com/zekielmp",
		"Message":    "Server is live...🤧",
	}

	w.WriteHeader(http.StatusOK)
	data, _ := json.MarshalIndent(res, "", "\t")
	_, err := w.Write(data)
	if err != nil {
		http.Error(w, "An error occurred, please try again", http.StatusBadRequest)
		return
	}
}
