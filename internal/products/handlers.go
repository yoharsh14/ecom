package products

import (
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
	// 2. Return JSON in an HTTP response

	products := []string{"hello", "world"}
	json.Write(w, 200, products)
}
