package service

import (
	"context"

	propertypb "property_service_v1/internal/proto"
	
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *PropertyService) GetPropertyByPropertyId(
	ctx context.Context,
	req *propertypb.GetPropertyByIdRequest,
) (*propertypb.GetPropertyByIdResponse, error) {

	if req.PropertyId == "" {
		return nil, status.Error(codes.InvalidArgument, "property_id is required")
	}
	
	property, err := s.repo.GetPropertyByID(ctx, req)
	if err != nil {
		return nil, status.Error(codes.NotFound, "property not found")
	}

	return &propertypb.GetPropertyByIdResponse{
		Property: property.Property,
		Status:   "SUCCESS",
		Message: "Property fetched successfully",
	}, nil
}
