package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsTemperatureExcursion(t *testing.T) {
	if IsTemperatureExcursion(4.5, 2.0, 8.0) {
		t.Fatal("4.5C should be within 2..8C range")
	}
	if !IsTemperatureExcursion(9.4, 2.0, 8.0) {
		t.Fatal("9.4C should trigger excursion")
	}
	if !IsTemperatureExcursion(1.2, 2.0, 8.0) {
		t.Fatal("1.2C should trigger excursion")
	}
}

func TestHandoverValidationRejectsEmptyFieldsAndBadTemp(t *testing.T) {
	srv := &Server{}
	mux := srv.routes()

	req1 := httptest.NewRequest(http.MethodPost, "/api/custody/handover", bytes.NewBufferString(`{"shipment_code":"","party_name":"A","hub_location":"B","temp_c":4}`))
	rec1 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty shipment_code, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/custody/handover", bytes.NewBufferString(`{"shipment_code":"SHP-1","party_name":"A","hub_location":"B","temp_c":99}`))
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for out-of-range temp_c, got %d", rec2.Code)
	}

	req3 := httptest.NewRequest(http.MethodGet, "/api/custody/handover", nil)
	rec3 := httptest.NewRecorder()
	mux.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET on handover, got %d", rec3.Code)
	}
}
