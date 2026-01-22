package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"

	"github.com/Racuwcka/service-courier/internal/handlers/api/courier/add"
	"github.com/Racuwcka/service-courier/internal/handlers/api/courier/get"
)

type RouteRegistrar interface {
	RegisterRoutes(r chi.Router)
}

type CourierHandlers struct {
	registrars []RouteRegistrar
}

func New(r ...RouteRegistrar) *CourierHandlers {
	return &CourierHandlers{
		registrars: r,
	}
}

func (h *CourierHandlers) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		render.JSON(w, r, "hello")
	})

	for _, registrar := range h.registrars {
		registrar.RegisterRoutes(r)
	}

	return r
}

// ProvideHandlers централизует регистрацию всех handlers в одном месте
// При добавлении нового handler нужно добавить его сюда
func ProvideHandlers(
	addHandler *add.Handler,
	getHandler *get.Handler,
) *CourierHandlers {
	return New(
		addHandler,
		getHandler,
	)
}
