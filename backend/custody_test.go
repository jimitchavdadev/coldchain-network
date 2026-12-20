package main

import "testing"

func TestIsTemperatureExcursion(t *testing.T) {
	if IsTemperatureExcursion(4.5, 2.0, 8.0) {
		t.Fatal("4.5C should be within 2..8C range")
	}
	if !IsTemperatureExcursion(9.4, 2.0, 8.0) {
		t.Fatal("9.4C should trigger excursion")
	}
}
