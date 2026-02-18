package models

import "time"

// Filter options for properties
type PropertyFilter struct {
	Category      string `json:"category,omitempty"`
	Status        string `json:"status,omitempty"`
	AdminApproved bool   `json:"admin_approved,omitempty"`
	City          string `json:"city,omitempty"`
}

// GetPropertiesByHostRequest - HTTP request payload
type GetPropertiesByHostRequest struct {
	HostID string         `json:"host_id"`
	Filter PropertyFilter `json:"filter,omitempty"`
	Search string         `json:"search,omitempty"`
}

// PropertyImage represents a property image
type PropertyImage struct {
	ImageID   int64  `json:"id"`
	ImageName string `json:"image_name"`
	ImageURL  string `json:"image_url"`
	ImageLabel string `json:"image_label"`
}

// PropertyDocument represents a property document
type PropertyDocument struct {
	DocID   int64  `json:"id"`
	DocName string `json:"doc_name"`
	DocURL  string `json:"doc_url"`
}

// Property represents a property with all details
type Property struct {
	ID                   string             `json:"id"`
	HostID               string             `json:"host_id"`
	OwnerFirstName       string             `json:"owner_first_name"`
	OwnerLastName        string             `json:"owner_last_name"`
	Name                 string             `json:"name"`
	Category             string             `json:"category"`
	Description          string             `json:"description"`
	Address              string             `json:"address"`
	City                 string             `json:"city"`
	State                *string            `json:"state"`
	Pincode              *string            `json:"pincode"`
	Latitude             *float64           `json:"latitude"`
	Longitude            *float64           `json:"longitude"`
	Amenities            []string           `json:"amenities"`
	Rules                []string           `json:"rules"`
	Images               []string           `json:"images"`
	CancellationPolicy   string             `json:"cancellation_policy"`
	CheckInTime          string             `json:"check_in_time"`
	CheckOutTime         string             `json:"check_out_time"`
	BasePrice            *float64           `json:"base_price"`
	Status               string             `json:"status"`
	AdminApproved        bool               `json:"admin_approved"`
	AdminNotes           *string            `json:"admin_notes"`
	CreatedAt            time.Time          `json:"created_at"`
	UpdatedAt            time.Time          `json:"updated_at"`
	GovernmentIDType     string             `json:"owner_government_id_type"`
	GovernmentIDNumber   string             `json:"owner_government_id_number"`
	GovernmentIDURL      string             `json:"owner_government_id_url"`
	PropertyDocumentURLs []string           `json:"property_document_urls"`
}

// ResponseData contains the array of properties
type ResponseData struct {
	Properties []Property `json:"properties"`
}

// GetPropertiesByHostResponse - HTTP response payload
type GetPropertiesByHostResponse struct {
	Data    ResponseData `json:"data"`
	Code    int          `json:"code"`
	Success bool         `json:"success"`
	Errors  []string     `json:"errors,omitempty"`
}
