package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"converter/internal/api/handlers"
	"converter/internal/rates"
	"converter/internal/router"
	"converter/internal/service"
)

func main() {
	// HTTP-клиент для внешнего API
	hc := &http.Client{Timeout: 10 * time.Second}

	// Инфраструктура
	provider := rates.NewFrankfurter(hc)

	// Бизнес-логика
	svc := service.NewConverter(provider)

	// slog на запись в файл чтобы middleware и хендлеры логировались туда:
	f, err := os.OpenFile("server.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal(err)
	}
	logger := slog.New(slog.NewJSONHandler(f, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// HTTP-слой
	h := handlers.New(svc, logger)
	r := router.New(h)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
