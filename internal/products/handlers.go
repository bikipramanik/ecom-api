package products

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/bikipramanik/ecom-api/internal/json"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// handler handles HTTP requests for products (like a Controller in backend or Screen+ViewModel bridge in Flutter).
// It reads HTTP params, calls the service layer, and writes JSON responses.
type handler struct {
	service Service
}

// NewHandler injects a Service into a new product handler.
func NewHandler(Service Service) *handler {
	return &handler{
		service: Service,
	}
}

// ListProducts handles GET /products and returns all products as JSON.
func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	// r.Context() cancels automatically if the client disconnects or times out.
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)
}

// FindProductById handles GET /products/{id} and returns a single product by ID.
func (h *handler) FindProductById(w http.ResponseWriter, r *http.Request) {
	// chi.URLParam extracts "{id}" from the URL as a string; ParseInt converts it to int64.
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	// Ask the service (business logic layer) to fetch the product.
	product, err := h.service.FindProductById(r.Context(), id)
	if err != nil {
		// pgx.ErrNoRows means the SQL query succeeded but 0 matching rows exist.
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "product not found", http.StatusNotFound)
			return
		}
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)
}
