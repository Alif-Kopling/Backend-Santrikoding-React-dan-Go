package structs

type errorResponse struct {
	success bool              `json:"success"`
	message string            `json:"message"`
	errors  map[string]string `json:"errors"`
}
