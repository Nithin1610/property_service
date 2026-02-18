package models

type CategoryDetailsRequest struct {
	HostId string `json:"host_id"`
}
type CategoryDetails struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
}
type CategoryDetailsResponse struct {
	Details []CategoryDetails `json:"details"`
	Code    int               `json:"code"`
	Success bool              `json:"success"`
	Errors  []string          `json:"errors,omitempty"`
}
