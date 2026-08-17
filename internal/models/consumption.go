package models

type ConsumptionResponse struct {
	Period    []string    `json:"period"`
	DataGraph []MeterData `json:"data_graph"`
}

type MeterData struct {
	MeterID            int       `json:"meter_id"`
	Address            string    `json:"address"`
	Active             []float64 `json:"active"`
	ReactiveInductive  []float64 `json:"reactive_inductive"`
	ReactiveCapacitive []float64 `json:"reactive_capacitive"`
	Exported           []float64 `json:"exported"`
}

type DailyConsumption struct {
	Period      string
	Consumption float64
}