package dto

// Request represents input from user for ticket checking.
type Request struct {
	Name        string
	Destination string
}

// NewRequest constructs a Request (simple factory/helper).
func NewRequest(name string, destination string) Request {
	return Request{
		Name:        name,
		Destination: destination,
	}
}
