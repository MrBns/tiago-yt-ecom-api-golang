package products

import (
	"log"
	"net/http"

	"github.com/mrbns/ecom-api-course/internal/json"
)

type handler struct {
	service Service
}

func NewProductHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Panicln(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusAccepted, products)
}
