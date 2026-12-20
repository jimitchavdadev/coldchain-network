package main

import "time"

type CustodyEvent struct {
	ID            int64     `json:"id"`
	RecordedAt    time.Time `json:"recorded_at"`
	ShipmentCode  string    `json:"shipment_code"`
	PartyName     string    `json:"party_name"`
	HubLocation   string    `json:"hub_location"`
	TempC         float64   `json:"temp_c"`
	ExcursionFlag bool      `json:"excursion_flag"`
	SignatureHash string    `json:"signature_hash"`
}

func IsTemperatureExcursion(tempC, minC, maxC float64) bool {
	return tempC < minC || tempC > maxC
}
