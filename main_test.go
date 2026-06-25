package main

import "testing"

func TestDivide(t *testing.T) {
	result, err := divide(10, 2)
	if err != nil {
		t.Errorf("failed got an error")
	} else if result != 5 {
		t.Errorf("Expected 5 got %f", result)
	}
}

func TestDivideByZero(t *testing.T) {
	result, err := divide(1, 0)
	if err == nil {
		t.Errorf("Expected error and result 0 bt got %f", result)
	}
}
