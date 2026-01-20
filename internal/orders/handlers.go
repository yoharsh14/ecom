package orders

import (
	"log"
	"net/http"

	json "github.com/yoharsh14/ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var orders createOrderParams
	log.Println(r.Body)
	if err := json.Read(r, &orders); err != nil {
		log.Println("Error occured in reading order", orders)
		json.Write(w, http.StatusNotAcceptable, err)
	}

	order, err := h.service.PlaceOrder(r.Context(), orders)

	if err != nil {
		log.Println("error has occured", err)
		json.Write(w, http.StatusInternalServerError, err)
	} else {
		json.Write(w, http.StatusCreated, order)
	}

}
