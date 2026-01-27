package add

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
	"github.com/Racuwcka/service-courier/internal/handlers/api/types/transport"
	"github.com/Racuwcka/service-courier/internal/handlers/response"
)

type Provider interface {
	Create(ctx context.Context, name string) (string, error)
}

type Handler struct {
	provider Provider
}

func New(p Provider) *Handler {
	return &Handler{
		provider: p,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/courier", h.Create)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req := transport.StoreRequest{}
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, response.Error(entity.ErrFailedRequest.Error()))
		return
	}

	if err := validator.New().Struct(req); err != nil {
		render.Status(r, http.StatusUnprocessableEntity)
		render.JSON(w, r, response.Error(entity.ErrFailedValidate.Error()))
		return
	}

	courierID, err := h.provider.Create(r.Context(), req.Name)
	if err != nil {
		log.Println(err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, response.Error("create courier failed"))
		return
	}

	render.JSON(w, r, transport.StoreResponse{
		Response:  response.OK(),
		CourierID: courierID,
	})
}
