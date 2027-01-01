package handlers

import (
	"net/http"

	"github.com/zekielmp/bank/internal/dto"
	resp "github.com/zekielmp/bank/internal/helpers"
)

type handler struct {
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req = &dto.RegisterRequest{}

	if err := resp.ReadJSON(w, r, req); err != nil {
		resp.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	/*Hash password*/
	
}
