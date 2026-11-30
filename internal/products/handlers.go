package products

import (
	"encoding/json"
	"net/http"
)

type handler struct {
	service Service
}

func NewHandler(Service Service) *handler {
	return &handler{
		service: Service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	//1. call the service -> ListProduct
	//2. return json in http response

	products := []string{"Hello", "world"}

	json.NewEncoder(w).Encode(products)
}
