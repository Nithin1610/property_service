package service

import (
	"context"
	"errors"
	propertypb "property_service_v1/internal/proto"

)

func (s *PropertyService) AddRooms(
	ctx context.Context,
	req *propertypb.AddRoomRequest,
) (*propertypb.AddRoomResponse, error){
	// minimal validation
	if req.PropertyId == "" || req.RoomName == "" {
		return &propertypb.AddRoomResponse{
			Message: "Required fields are missing",
		}, errors.New("missing required fields")
	}

	return s.repo.AddRooms(ctx, req)
}