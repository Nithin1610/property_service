package repository

import (
	"context"
	"fmt"
	propertypb "property_service_v1/internal/proto"

	"github.com/google/uuid"
)

func (r *propertyRepository) AddRooms(
	ctx context.Context,
	req *propertypb.AddRoomRequest,
) (*propertypb.AddRoomResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return &propertypb.AddRoomResponse{
			Status:  "",
			Message: "Unable to begin transaction",
		}, err
	}
	defer tx.Rollback()
	query := `
	INSERT INTO units (
	 property_id,
	 room_name,
	 floor_number,
	 room_type_id,
	 tenure_Details_id,
	 room_amenities,
	 guest_count,
	 price_per_hour,
	 price_per_day,
	 maximum_price_range,
	 minimum_price_range,
	 hourly_enabled
	)VALUES(
	$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)RETURNING id
	`
	var roomID uuid.UUID
	err = tx.QueryRowContext(
		ctx,
		query,
		req.PropertyId,
		req.RoomName,
		req.FloorNumber,
		req.RoomTypeId,
		req.TenureDetailsId,
		req.RoomAmenities,
		req.GuestCount,
		req.PricePerHour,
		req.PricePerDay,
		req.MaximumPriceRange,
		req.MinimumPriceRange,
		req.HourlyEnabled,
	).Scan(&roomID)
	if err != nil {
		fmt.Println("error", err)
		return &propertypb.AddRoomResponse{
			Message: "unable to insert to database",
		}, nil
	}
	//Room -Images
	for _, images := range req.Images {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO unit_images(unit_id,image_name,image_url)VALUES($1,$2,$3)`,
			roomID,
			images.ImageName,
			images.ImageUrl,
		)
		if err != nil {
			return &propertypb.AddRoomResponse{
				Message: "unable to processroom images",
			}, nil
		}
	}
	return &propertypb.AddRoomResponse{
		Room: &propertypb.Room{
			Id:         roomID.String(),
			PropertyId: req.PropertyId,
		},
		Status:  "SUCCESS",
		Message: "Room Added successfully",
	}, nil
}
