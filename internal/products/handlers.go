package products

import (
	"log"
	"net/http"
	"strconv"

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
	q := r.URL.Query()
	// name := q.Get("name")
	limitStr := q.Get("limit")
	offsetStr := q.Get("offset")
	log.Println(q["name"])
	if _, ok := q["name"]; ok {
		log.Println("limit and offset api called")
		limit, _ := strconv.ParseInt(limitStr, 10, 32)
		offset, _ := strconv.ParseInt(offsetStr, 10, 32)
		products, _ := h.service.FindOnNameLimitOffset(r.Context(), int32(limit), int32(offset))
		json.Write(w, 200, products)
	} else {

		products, err := h.service.ListProducts(r.Context())
		if err != nil {
			log.Println("Error has occured", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// 2. Return JSON in an HTTP response

		json.Write(w, 200, products)
	}
}
