package products

import (
	"log"
	"net/http"

	"github.com/yoharsh14/ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// 1. Call the service -> ListProduct
	err := h.service.ListProducts(r.Context())
	if err != nil{
		log.Println("Error has occured",err)
		http.Error(w,err.Error(),http.StatusInternalServerError)
		return
	}
	// 2. Return JSON in an HTTP response

	products := struct {
		Products []string `json:"products"`
	}{}
	
	json.Write(w, 200, products)
}
