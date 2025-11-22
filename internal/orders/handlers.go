package orders

import (
	"log"
	"net/http"

	"github.com/mrbns/ecom-api-course/internal/json"
)

type handler struct {
	service OrderService
}

func NewOrderHandler(service OrderService) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	body := new(createOrderParams)
	if err := json.Read(r, body); err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	order, err := h.service.PlaceOrder(r.Context(), body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusCreated, map[string]any{
		"created": order,
	})

}
