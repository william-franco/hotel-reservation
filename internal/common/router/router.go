package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/hotel-reservation/internal/common/config"
	"github.com/william-franco/hotel-reservation/internal/common/database"
	appmiddleware "github.com/william-franco/hotel-reservation/internal/common/middleware"
	addresshandler "github.com/william-franco/hotel-reservation/internal/features/address/handler"
	authhandler "github.com/william-franco/hotel-reservation/internal/features/auth/handler"
	authrepo "github.com/william-franco/hotel-reservation/internal/features/auth/repository"
	authservice "github.com/william-franco/hotel-reservation/internal/features/auth/service"
	clientshandler "github.com/william-franco/hotel-reservation/internal/features/clients/handler"
	clientsservice "github.com/william-franco/hotel-reservation/internal/features/clients/service"
	healthhandler "github.com/william-franco/hotel-reservation/internal/features/health/handler"
	reservationshandler "github.com/william-franco/hotel-reservation/internal/features/reservations/handler"
	reservationsrepo "github.com/william-franco/hotel-reservation/internal/features/reservations/repository"
	reservationsservice "github.com/william-franco/hotel-reservation/internal/features/reservations/service"
	roomshandler "github.com/william-franco/hotel-reservation/internal/features/rooms/handler"
	roomsrepo "github.com/william-franco/hotel-reservation/internal/features/rooms/repository"
	roomsservice "github.com/william-franco/hotel-reservation/internal/features/rooms/service"

	_ "github.com/william-franco/hotel-reservation/docs"
)

// New builds the HTTP router.
func New(db *database.DB) http.Handler {
	authRepository := authrepo.New(db)
	roomsRepository := roomsrepo.New(db)
	reservationsRepository := reservationsrepo.New(db)

	adminAuth := authservice.NewAdminAuthService(authRepository)
	clientAuth := authservice.NewClientAuthService(authRepository, nil)
	roomsSvc := roomsservice.NewRoomsService(roomsRepository)
	resSvc := reservationsservice.NewReservationsService(reservationsRepository, roomsRepository)
	clientsSvc := clientsservice.NewClientsService(authRepository)

	healthH := &healthhandler.HealthHandler{}
	adminAuthH := authhandler.NewAdminAuthHandler(adminAuth)
	clientAuthH := authhandler.NewClientAuthHandler(clientAuth)
	addressH := addresshandler.NewAddressHandler()
	roomsH := roomshandler.NewRoomsHandler(roomsSvc)
	resH := reservationshandler.NewReservationsHandler(resSvc)
	clientsH := clientshandler.NewClientsHandler(clientsSvc, resSvc)

	r := chi.NewRouter()
	log := appmiddleware.NewLogger()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS())
	r.Use(appmiddleware.AccessLog(log))
	r.Use(middleware.Recoverer)

	r.Get("/health", healthH.Get)
	if config.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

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
