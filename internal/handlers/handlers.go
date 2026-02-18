package handler

// import (
// 	"context"

// 	"property_service_v1/internal/service"
// 	propertypb "property_service_v1/internal/proto"
// )

// type PropertyGRPCHandler struct {
// 	propertypb.UnimplementedPropertyServiceServer
// 	service *service.PropertyService
// }

// func NewPropertyGRPCHandler(service *service.PropertyService) *PropertyGRPCHandler {
// 	return &PropertyGRPCHandler{service: service}
// }

// // func (h *PropertyGRPCHandler) GetProperty(
// // 	ctx context.Context,
// // 	req *propertypb.GetPropertyRequest,
// // ) (*propertypb.Property, error) {

// // 	p, err := h.service.GetProperty(ctx, req.PropertyId)
// // 	if err != nil {
// // 		return nil, err
// // 	}

// // 	return &propertypb.Property{
// // 		Id:                    p.Id,
// // 		HostId:                p.HostId,
// // 		OwnerFirstName:        p.OwnerFirstName,
// // 		OwnerLastName:         p.OwnerLastName,
// // 		Category:              p.Category,
// // 		DefaultCheckInTime:    p.DefaultCheckInTime,
// // 		DefaultCheckOutTime:   p.DefaultCheckOutTime,
// // 		Description:           p.Description,
// // 		GovernmentTypeId:      p.GovernmentTypeId,
// // 		GovernmentIdNumber:    p.GovernmentIdNumber,
// // 		GovernmentIdUrl:       p.GovernmentIdUrl,
// // 		Amenities:             p.Amenities,
// // 		CancellationPolicy:    p.CancellationPolicy,
// // 		Address:               p.Address,
// // 		State:                 p.State,
// // 		City:                  p.City,
// // 		PostalCode:            p.PostalCode,
// // 		Latitude:              p.Latitude,
// // 		Longitude:             p.Longitude,
// // 		Status:                p.Status,
// // 		AdminApproved:         p.AdminApproved,
// // 		CreatedAt:             p.CreatedAt,
// // 		UpdatedAt:             p.UpdatedAt,
// // 	}, nil
// // }
// func (h *PropertyGRPCHandler) AddProperty(
// 	ctx context.Context,
// 	req *propertypb.AddPropertyRequest,
// ) (*propertypb.AddPropertyResponse, error) {

// 	propertyID, err := h.service.AddProperty(ctx, req)
// 	if err != nil {
// 		return &propertypb.AddPropertyResponse{
// 			Status:    "FAILED",
// 			ErrorCode: "PROPERTY_CREATE_FAILED",
// 			Message:   err.Error(),
// 		}, nil
// 	}

// 	return &propertypb.AddPropertyResponse{
// 		Property: &propertypb.Property{
// 			Id:             propertyID.String(),
// 			HostId:         req.HostId,
// 			OwnerFirstName: req.OwnerFirstName,
// 			OwnerLastName:  req.OwnerLastName,
// 			PropertyName:   req.PropertyName,
// 			CategoryId:     req.CategoryId,
// 			AdminApproved:  false,
// 		},
// 		Status:  "SUCCESS",
// 		Message: "Property created successfully",
// 	}, nil
// }
