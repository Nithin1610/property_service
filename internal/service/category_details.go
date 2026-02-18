package service

import (
	"context"
	"property_service_v1/internal/models"
)

func (s *PropertyService) CategoryDetails(
	ctx context.Context,
	req *models.CategoryDetailsRequest,
) (*models.CategoryDetailsResponse, error) {
	// minimal validation
	if req.HostId == "" {
		return &models.CategoryDetailsResponse{
			Code:    400,
			Success: false,
			Errors:  []string{"host_id is required"},
		}, nil
	}

	return s.repo.CategoryDetails(ctx, req)
}
