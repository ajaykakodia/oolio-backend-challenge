package domain

// ApiResponse represents a standard API response
type ApiResponse struct {
	Code    int32  `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}
