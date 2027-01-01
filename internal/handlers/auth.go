package handlers

import "net/http"

type handler struct {
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SignUp(w http.ResponseWriter, r *http.Request) {
	
}
