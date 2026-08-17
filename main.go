package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	_ "modernc.org/sqlite"
)

type ConsumptionResponse struct {
	Period    []string    `json:"period"`
	DataGraph []GraphData `json:"data_graph"`
}

type GraphData struct {
	MeterID            int       `json:"meter_id"`
	Address            string    `json:"address"`
	Active             []float64 `json:"active"`
	ReactiveInductive  []float64 `json:"reactive_inductive"`
	ReactiveCapacitive []float64 `json:"reactive_capacitive"`
	Exported           []float64 `json:"exported"`
}

func main() {
	http.HandleFunc("/consumption", consumptionHandler)

	log.Println("Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func consumptionHandler(w http.ResponseWriter, r *http.Request) {

	db, err := sql.Open("sqlite", "bia.db")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer db.Close()

	metersIDs := r.URL.Query().Get("meters_ids")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	kindPeriod := r.URL.Query().Get("kind_period")

	meterList := strings.Split(metersIDs, ",")

	log.Println("meters:", meterList)
	log.Println("start:", startDate)
	log.Println("end:", endDate)
	log.Println("kind:", kindPeriod)

	var query string

	if kindPeriod == "monthly" {

		query = `
			SELECT
				substr(Field4,1,7) as period,
				MAX(Field3) - MIN(Field3) as consumption
			FROM consumos
			WHERE Field2 = ?
			AND Field4 >= ?
			AND Field4 <= ?
			GROUP BY substr(Field4,1,7)
			ORDER BY substr(Field4,1,7)
		`

	} else if kindPeriod == "weekly" {

		query = `
			SELECT
				substr(Field4,1,7) || '-W' ||
				printf('%02d',
					((CAST(substr(Field4,9,2) AS INTEGER)-1)/7)+1
				) as period,
				MAX(Field3) - MIN(Field3) as consumption
			FROM consumos
			WHERE Field2 = ?
			AND Field4 >= ?
			AND Field4 <= ?
			GROUP BY
				substr(Field4,1,7),
				((CAST(substr(Field4,9,2) AS INTEGER)-1)/7)
			ORDER BY
				substr(Field4,1,7),
				((CAST(substr(Field4,9,2) AS INTEGER)-1)/7)
		`

	} else {

		query = `
			SELECT
				substr(Field4,1,10) as period,
				MAX(Field3) - MIN(Field3) as consumption
			FROM consumos
			WHERE Field2 = ?
			AND Field4 >= ?
			AND Field4 <= ?
			GROUP BY substr(Field4,1,10)
			ORDER BY substr(Field4,1,10)
		`
	}

	var response ConsumptionResponse

	for index, meterID := range meterList {

		rows, err := db.Query(query, meterID, startDate, endDate)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		var periods []string
		var active []float64

		for rows.Next() {

			var period string
			var total float64

			err := rows.Scan(&period, &total)
			if err != nil {
				rows.Close()
				http.Error(w, err.Error(), 500)
				return
			}

			if index == 0 {
				periods = append(periods, period)
			}

			active = append(active, total)
		}

		rows.Close()

		if index == 0 {
			response.Period = periods
		}

		meterIDInt := 0
		fmt.Sscanf(meterID, "%d", &meterIDInt)

		zeros := make([]float64, len(active))

		response.DataGraph = append(response.DataGraph, GraphData{
			MeterID:            meterIDInt,
			Address:            "Direccion mock",
			Active:             active,
			ReactiveInductive:  zeros,
			ReactiveCapacitive: zeros,
			Exported:           zeros,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}