package service

import (
	"context"

	"property_service_v1/internal/models"
)

func (s *PropertyService) GetPropertiesByHost(
	ctx context.Context,
	req *models.GetPropertiesByHostRequest,
) (*models.GetPropertiesByHostResponse, error) {

	if req.HostID == "" {
		return &models.GetPropertiesByHostResponse{
			Code:    400,
			Success: false,
			Errors:  []string{"host_id is required"},
		}, nil
	}

	resp, err := s.repo.GetPropertiesByHost(ctx, req)
	if err != nil {
		return &models.GetPropertiesByHostResponse{
			Code:    500,
			Success: false,
			Errors:  []string{err.Error()},
		}, nil
	}

	return resp, nil
}
