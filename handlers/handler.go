package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"unit-converter/models"
)

var lengthFactors = map[string]float64{
	"millimeter": 0.001,
	"centimeter": 0.01,
	"meter":      1,
	"kilometer":  1000,
	"inch":       0.0254,
	"foot":       0.3048,
	"yard":       0.9144,
	"mile":       1609.344,
}

var weightFactors = map[string]float64{
	"milligram": 0.000001,
	"gram":      0.001,
	"kilogram":  1,
	"ounce":     0.028349523125,
	"pound":     0.45359237,
}

func ConversionRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.ConversionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	inputValue := req.InputValue
	from := req.From
	to := req.To

	var result float64

	switch req.Type {

	case "Length":
		fromFactor, ok := lengthFactors[from]
		if !ok {
			http.Error(w, "Invalid from unit", http.StatusBadRequest)
			return
		}

		toFactor, ok := lengthFactors[to]
		if !ok {
			http.Error(w, "Invalid to unit", http.StatusBadRequest)
			return
		}

		result = inputValue * fromFactor / toFactor

	case "Weight":
		fromFactor, ok := weightFactors[from]
		if !ok {
			http.Error(w, "Invalid from unit", http.StatusBadRequest)
			return
		}

		toFactor, ok := weightFactors[to]
		if !ok {
			http.Error(w, "Invalid to unit", http.StatusBadRequest)
			return
		}

		result = inputValue * fromFactor / toFactor

	case "Temperature":
		switch from {
		case "Celsius":
			result = inputValue
		case "Fahrenheit":
			result = (inputValue - 32) * 5 / 9
		case "Kelvin":
			result = inputValue - 273.15
		default:
			http.Error(w, "Invalid from type", http.StatusBadRequest)
			return
		}

		switch to {
		case "Celsius":
			// no-op
		case "Fahrenheit":
			result = result*9/5 + 32
		case "Kelvin":
			result += 273.15
		default:
			http.Error(w, "Invalid to type", http.StatusBadRequest)
			return
		}

	default:
		http.Error(w, "Types allowed are: Length, Weight, Temperature", http.StatusBadRequest)
		return
	}

	resp := models.ConversionResponse{
		Result: strconv.FormatFloat(result, 'f', -1, 64),
		Unit:   to,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&resp)
}
