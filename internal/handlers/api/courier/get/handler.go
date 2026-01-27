package get

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
	"github.com/Racuwcka/service-courier/internal/handlers/api/types/transport"
	"github.com/Racuwcka/service-courier/internal/handlers/response"
)

type Provider interface {
	Get(ctx context.Context, id string) (*entity.Courier, error)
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
	r.Get("/courier/{id}", h.Get)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	courier, err := h.provider.Get(r.Context(), id)
	if err != nil {
		log.Println(err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, response.Error("get courier failed"))
		return
	}

	render.JSON(w, r, transport.GetResponse{
		Response: response.OK(),
		Courier: transport.CourierDTO{
			ID:        courier.ID,
			Name:      courier.Name,
			CreatedAt: courier.CreatedAt,
		},
	})
}
