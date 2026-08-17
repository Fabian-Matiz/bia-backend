package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConsumptionEndpointExists(t *testing.T) {

	req := httptest.NewRequest(
		"GET",
		"/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-06-10&kind_period=daily",
		nil,
	)

	w := httptest.NewRecorder()

	consumptionHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperaba 200 y obtuvo %d", w.Code)
	}
}

func TestConsumptionWithoutKindPeriod(t *testing.T) {

	req := httptest.NewRequest(
		"GET",
		"/consumption?meters_ids=1&start_date=2023-06-01&end_date=2023-06-10",
		nil,
	)

	w := httptest.NewRecorder()

	consumptionHandler(w, req)

	if w.Code == http.StatusInternalServerError {
		t.Error("no debería devolver error 500")
	}
}

func TestSimpleMath(t *testing.T) {

	resultado := 2 + 2

	if resultado != 4 {
		t.Error("la suma debería ser 4")
	}
}