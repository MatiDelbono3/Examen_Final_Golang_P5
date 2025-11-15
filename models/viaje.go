package models

type Viaje struct {
	DistanciasKm     []float64 `json:"distancias_km"`     // Distancia recorrida por tramo
	CostoCombustible float64   `json:"costo_combustible"` // Costo por litro
	ConsumoPorKm     float64   `json:"consumo_por_km"`    // Litros por km
}
