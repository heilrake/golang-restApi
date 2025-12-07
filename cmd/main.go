package main

import (
	"hello-go/internal/calculationService"
	"hello-go/internal/config"
	"hello-go/internal/db"
	"hello-go/internal/handlers"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

func main() {
	cfg := config.Load()

	dataBase, err := db.InitDB(cfg)
	if err != nil {
		log.Fatalf("Could not connect to db: %v", err)
	}

	calcRepo := calculationService.NewCalculationRepository(dataBase)
	calcService := calculationService.NewCalculationServer(calcRepo)
	calcHandlers := handlers.NewCalculationHandler(calcService)

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.CORS())
	e.Use(middleware.Recover())

	e.GET("/calculations", calcHandlers.GetCalculations)
	e.POST("/calculations", calcHandlers.CreateCalculation)
	e.GET("/calculations/:id", calcHandlers.GetCalculationByID)
	e.DELETE("/calculations/:id", calcHandlers.DeleteCalculation)

	if err := e.Start(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
