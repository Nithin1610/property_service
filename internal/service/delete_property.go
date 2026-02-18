package service

import (
	"context"

	"property_service_v1/internal/models"
)

func (s *PropertyService) DeleteProperty(
	ctx context.Context,
	req *models.DeletePropertyRequest,
) (*models.DeletePropertyResponse, error) {

	if req.HostID == "" {
		return &models.DeletePropertyResponse{
			Code:    400,
			Success: false,
			Errors:  []string{"host_id is required"},
		}, nil
	}

	if req.PropertyID == "" {
		return &models.DeletePropertyResponse{
			Code:    400,
			Success: false,
			Errors:  []string{"property_id is required"},
		}, nil
	}

	resp, err := s.repo.DeleteProperty(ctx, req)
	if err != nil {
		return &models.DeletePropertyResponse{
			Code:    500,
			Success: false,
			Errors:  []string{err.Error()},
		}, nil
	}

	return resp, nil
}
