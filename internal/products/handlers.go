package products

import (
	"net/http"

	"github.com/bikipramanik/ecom-api/internal/json"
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

	products := struct {
		Products []string `josn:"products"`
	}{}

	json.Write(w, http.StatusOK, products)
}
