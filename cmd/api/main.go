// Command api wires the pointcard feature together and starts the HTTP
// server. Its only responsibilities are: read config, open the DB
// connection, construct infra repositories, construct usecases, construct
// handlers, register routes, and listen. It contains no business logic and
// no SQL of its own.
package main

import (
	"log"
	"net/http"

	"yuyake-point/internal/pointcard/handler"
	"yuyake-point/internal/pointcard/infra"
	"yuyake-point/internal/pointcard/usecase"
	"yuyake-point/internal/shared/config"
	"yuyake-point/internal/shared/db"
)

func main() {
	cfg := config.Load()

	sqlDB, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer sqlDB.Close()

	visitorRepo := infra.NewVisitorRepository(sqlDB)
	eventRepo := infra.NewEventRepository(sqlDB)
	stampRepo := infra.NewStampRepository(sqlDB)

	registerVisitorUsecase := usecase.NewRegisterVisitorUsecase(visitorRepo)
	registerEventUsecase := usecase.NewRegisterEventUsecase(eventRepo)
	addStampUsecase := usecase.NewAddStampUsecase(visitorRepo, eventRepo, stampRepo)
	getPointCardUsecase := usecase.NewGetPointCardUsecase(visitorRepo, stampRepo)

	visitorHandler := handler.NewVisitorHandler(registerVisitorUsecase)
	eventHandler := handler.NewEventHandler(registerEventUsecase)
	stampHandler := handler.NewStampHandler(addStampUsecase)
	pointCardHandler := handler.NewPointCardHandler(getPointCardUsecase)

	router := handler.NewRouter(visitorHandler, eventHandler, stampHandler, pointCardHandler)

	log.Printf("listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
