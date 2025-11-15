package main

import (
	handler "Examen_Final_Golang_P5/handlers"
	service "Examen_Final_Golang_P5/services"

	"github.com/gin-gonic/gin"
)

var (
	router *gin.Engine

	logisticaHandler *handler.LogisticaHandler
)

func main() {

	router = gin.Default()

	dependencies()

	mappingRoutes()

	router.Run(":8080")
}

func mappingRoutes() {

	groupLogistica := router.Group("/logistica")
	groupLogistica.POST("/distanciaTotal", logisticaHandler.CalcularDistanciaTotal)
	groupLogistica.POST("/costoCombustible", logisticaHandler.CalcularCostoCombustible)
	groupLogistica.POST("/eficiencia", logisticaHandler.CalcularEficiencia)
}

func dependencies() {

	logisticaService := service.NewLogisticaService()

	// Pasar instancia al handler
	logisticaHandler = handler.NewLogisticaHandler(logisticaService)
}
