package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/william-franco/hotel-reservation/internal/config"
	"github.com/william-franco/hotel-reservation/internal/handler"
	appmiddleware "github.com/william-franco/hotel-reservation/internal/middleware"
	"github.com/william-franco/hotel-reservation/internal/store"
)

// @title           Hotel Reservation Go API
// @version         1.0
// @description     Hotel rooms and date-range reservations with admin/client JWT, ViaCEP, SQLite.
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	st, err := store.Open(config.DBPath())
	if err != nil {
		slog.Error("database", slog.Any("err", err))
		os.Exit(1)
	}
	defer st.Close()

	addr := fmt.Sprintf(":%s", port)
	logger := appmiddleware.NewLogger()
	logger.Info("server start", slog.String("addr", addr))
	if err := http.ListenAndServe(addr, handler.NewRouter(st)); err != nil {
		logger.Error("server stopped", slog.Any("err", err))
		os.Exit(1)
	}
}