package services

import (
	"Examen_Final_Golang_P5/models"
	"errors"
)

type LogisticaInterface interface {
	CalcularDistanciaTotal(models.Viaje) (float64, error)
	CalcularCostoCombustible(models.Viaje) (float64, error)
	CalcularEficiencia(models.Eficiencia) (float64, error)
}

type LogisticaService struct{}

func NewLogisticaService() *LogisticaService {
	return &LogisticaService{}
}

// ----------------------------------------------------
// 1️⃣ CalcularDistanciaTotal
// ----------------------------------------------------
func (l *LogisticaService) CalcularDistanciaTotal(r models.Viaje) (float64, error) {

	if len(r.DistanciasKm) == 0 {
		return 0, errors.New("la lista de distancias está vacía")
	}

	total := 0.0
	for _, tramo := range r.DistanciasKm {
		if tramo < 0 {
			return 0, errors.New("no puede haber tramos con distancia negativa")
		}
		total += tramo
	}

	return total, nil
}

// ----------------------------------------------------
// 2️⃣ CalcularCostoCombustible
// ----------------------------------------------------
func (l *LogisticaService) CalcularCostoCombustible(r models.Viaje) (float64, error) {

	if r.ConsumoPorKm <= 0 {
		return 0, errors.New("el consumo por km debe ser mayor a 0")
	}

	if r.CostoCombustible <= 0 {
		return 0, errors.New("el costo de combustible debe ser mayor a 0")
	}

	distanciaTotal := 0.0
	for _, tramo := range r.DistanciasKm {
		if tramo < 0 {
			return 0, errors.New("no puede haber tramos con distancia negativa")
		}
		distanciaTotal += tramo
	}

	costoTotal := distanciaTotal * r.ConsumoPorKm * r.CostoCombustible

	return costoTotal, nil
}

// ----------------------------------------------------
// 3️⃣ CalcularEficiencia
// ----------------------------------------------------
func (l *LogisticaService) CalcularEficiencia(e models.Eficiencia) (float64, error) {

	if e.TiempoTotalHoras <= 0 {
		return 0, errors.New("el tiempo total debe ser mayor a 0")
	}

	if e.KilometrosRecorridos <= 0 {
		return 0, errors.New("los kilómetros recorridos deben ser mayores a 0")
	}

	eficiencia := e.KilometrosRecorridos / e.TiempoTotalHoras

	return eficiencia, nil
}
