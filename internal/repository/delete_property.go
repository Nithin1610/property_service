package repository

import (
	"context"
	"fmt"
	"time"

	"property_service_v1/internal/models"
)

func (r *propertyRepository) DeleteProperty(
	ctx context.Context,
	req *models.DeletePropertyRequest,
) (*models.DeletePropertyResponse, error) {
	response := &models.DeletePropertyResponse{
		Code:    200,
		Success: true,
		Errors:  []string{},
	}

	// Validate inputs
	if req.HostID == "" {
		response.Code = 400
		response.Success = false
		response.Errors = append(response.Errors, "host_id is required")
	}

	if req.PropertyID == "" {
		response.Code = 400
		response.Success = false
		response.Errors = append(response.Errors, "property_id is required")
	}

	if response.Code != 200 {
		return response, nil
	}

	// Verify that the property belongs to the host
	var hostID string
	checkQuery := "SELECT host_id FROM properties WHERE id = $1 AND deleted_at IS NULL"
	err := r.db.QueryRowContext(ctx, checkQuery, req.PropertyID).Scan(&hostID)
	if err != nil {
		response.Code = 404
		response.Success = false
		response.Errors = append(response.Errors, "property not found")
		return response, nil
	}

	if hostID != req.HostID {
		response.Code = 403
		response.Success = false
		response.Errors = append(response.Errors, "property does not belong to this host")
		return response, nil
	}

	// Soft delete by setting deleted_at timestamp
	deleteQuery := "UPDATE properties SET deleted_at = $1 WHERE id = $2"
	_, err = r.db.ExecContext(ctx, deleteQuery, time.Now(), req.PropertyID)
	if err != nil {
		response.Code = 500
		response.Success = false
		response.Errors = append(response.Errors, fmt.Sprintf("failed to delete property: %v", err))
		return response, nil
	}

	return response, nil
}
