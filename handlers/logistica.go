package handler

import (
	"Examen_Final_Golang_P5/models"
	service "Examen_Final_Golang_P5/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LogisticaHandler struct {
	logisticaService service.LogisticaInterface
}

func NewLogisticaHandler(logisticaService service.LogisticaInterface) *LogisticaHandler {
	return &LogisticaHandler{
		logisticaService: logisticaService,
	}
}

// ---------------------------------------------------------
// 1️⃣ POST /logistica/distanciaTotal
// ---------------------------------------------------------
func (h *LogisticaHandler) CalcularDistanciaTotal(c *gin.Context) {
	var ruta models.Viaje

	if err := c.ShouldBindJSON(&ruta); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error en el formato del JSON"})
		return
	}

	total, err := h.logisticaService.CalcularDistanciaTotal(ruta)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"distancia_total": total})
}

// ---------------------------------------------------------
// 2️⃣ POST /logistica/costoCombustible
// ---------------------------------------------------------
func (h *LogisticaHandler) CalcularCostoCombustible(c *gin.Context) {
	var ruta models.Viaje

	if err := c.ShouldBindJSON(&ruta); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error en el formato del JSON"})
		return
	}

	costo, err := h.logisticaService.CalcularCostoCombustible(ruta)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"costo_total_combustible": costo})
}

// ---------------------------------------------------------
// 3️⃣ POST /logistica/eficiencia
// ---------------------------------------------------------
func (h *LogisticaHandler) CalcularEficiencia(c *gin.Context) {
	var eficiencia models.Eficiencia

	if err := c.ShouldBindJSON(&eficiencia); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error en el formato del JSON"})
		return
	}

	resultado, err := h.logisticaService.CalcularEficiencia(eficiencia)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"eficiencia_km_h": resultado})
}
