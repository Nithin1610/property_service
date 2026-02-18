package service

import (
	"context"
	"errors"
	propertypb "property_service_v1/internal/proto"

)

func (s *PropertyService) AddProperty(
	ctx context.Context,
	req *propertypb.AddPropertyRequest,
) (*propertypb.AddPropertyResponse, error) {

	// minimal validation
	if req.HostId == "" || req.PropertyName == "" {
		return &propertypb.AddPropertyResponse{
			Message: "Required fields are missing",
		}, errors.New("missing required fields")
	}

	return s.repo.AddProperty(ctx, req)
}
