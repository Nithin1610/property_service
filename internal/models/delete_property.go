package models

// DeletePropertyRequest - HTTP request payload
type DeletePropertyRequest struct {
	HostID     string `json:"host_id"`
	PropertyID string `json:"property_id"`
}

// DeletePropertyResponse - HTTP response payload
type DeletePropertyResponse struct {
	Code    int      `json:"code"`
	Success bool     `json:"success"`
	Errors  []string `json:"errors,omitempty"`
}
