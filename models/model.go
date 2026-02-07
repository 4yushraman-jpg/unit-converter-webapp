package models

type ConversionRequest struct {
	Type       string  `json:"type"`
	InputValue float64 `json:"input_value"`
	From       string  `json:"from"`
	To         string  `json:"to"`
}

type ConversionResponse struct {
	Result string `json:"result"`
	Unit   string `json:"unit"`
}
