package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/hotel-reservation/internal/config"
	appmiddleware "github.com/william-franco/hotel-reservation/internal/middleware"
	"github.com/william-franco/hotel-reservation/internal/service"
	"github.com/william-franco/hotel-reservation/internal/store"

	_ "github.com/william-franco/hotel-reservation/docs"
)

func NewRouter(st *store.Store) http.Handler {
	adminAuth := service.NewAdminAuthService(st)
	clientAuth := service.NewClientAuthService(st, nil)
	roomsSvc := service.NewRoomsService(st)
	resSvc := service.NewReservationsService(st)
	clientsSvc := service.NewClientsService(st)

	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", (&HealthHandler{}).Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	adminAuthH := NewAdminAuthHandler(adminAuth)
	clientAuthH := NewClientAuthHandler(clientAuth)
	addressH := NewAddressHandler()
	roomsH := NewRoomsHandler(roomsSvc)
	resH := NewReservationsHandler(resSvc)
	clientsH := NewClientsHandler(clientsSvc, resSvc)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/admin/login", adminAuthH.Login)
		r.Post("/auth/client/register", clientAuthH.Register)
		r.Post("/auth/client/login", clientAuthH.Login)
		r.Get("/address/cep/{cep}", addressH.GetByCEP)

		r.Get("/rooms", roomsH.List)
		r.Get("/rooms/{id}", roomsH.GetByID)
		r.Get("/reservations/{id}", resH.GetByID)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireAdmin())
			r.Post("/rooms", roomsH.Create)
			r.Put("/rooms/{id}", roomsH.Update)
			r.Delete("/rooms/{id}", roomsH.Delete)
		})

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.RequireClient())
			r.Post("/reservations", resH.Create)
			r.Get("/clients/me", clientsH.Me)
			r.Get("/clients/me/reservations", clientsH.MyReservations)
		})
	})

	return r
}