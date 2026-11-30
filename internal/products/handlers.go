package products

import (
	"log"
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
	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	products := struct {
		Products []string `josn:"products"`
	}{}

	json.Write(w, http.StatusOK, products)
}
