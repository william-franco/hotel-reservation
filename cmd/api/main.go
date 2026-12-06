package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/william-franco/hotel-reservation/internal/common/config"
	"github.com/william-franco/hotel-reservation/internal/common/database"
	appmiddleware "github.com/william-franco/hotel-reservation/internal/common/middleware"
	"github.com/william-franco/hotel-reservation/internal/common/router"
)

// @title           Hotel Reservation Go API
// @version         1.0
// @description     Hotel rooms and date-range reservations with admin/client JWT, ViaCEP, SQLite.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    https://github.com/william-franco/hotel-reservation

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8093
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := config.DBPath()
	db, err := database.Open(dbPath)
	if err != nil {
		slog.Error("database", slog.Any("err", err))
		os.Exit(1)
	}
	defer db.Close()

	addr := fmt.Sprintf(":%s", port)
	logger := appmiddleware.NewLogger()
	logger.Info("server start", slog.String("addr", addr), slog.String("db", dbPath))
	if err := http.ListenAndServe(addr, router.New(db)); err != nil {
		logger.Error("server stopped", slog.Any("err", err))
		os.Exit(1)
	}
}
