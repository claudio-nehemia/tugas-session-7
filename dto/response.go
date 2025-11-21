package dto

// Response is used to present the result to handler/main.
type Response struct {
	Penumpang   string
	Tujuan      string
	Harga       float64
	Found       bool
	Error       string
}