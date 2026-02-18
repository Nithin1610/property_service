package service

import (
	"context"
	"errors"
	propertypb "property_service_v1/internal/proto"
)

func (s *PropertyService) UpdateProperty(
	ctx context.Context,
	req *propertypb.UpdatePropertyRequest,
) (*propertypb.UpdatePropertyResponse, error) {

	// minimal validation 
	if req.PropertyId == "" {
		return &propertypb.UpdatePropertyResponse{
			Status:  "FAIL",
			Message: "property_id is required",
		}, errors.New("missing property_id")
	}

	return s.repo.UpdateProperty(ctx, req)
}
