package repository

import (
	"context"
	propertypb "property_service_v1/internal/proto"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (r *propertyRepository) AddProperty(
	ctx context.Context,
	req *propertypb.AddPropertyRequest,
) (*propertypb.AddPropertyResponse, error) {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return &propertypb.AddPropertyResponse{
			ErrorCode: "",
			Message:   "Unable to begin transaction",
		}, err
	}
	defer tx.Rollback()

	// Insert into properties
	query := `
	INSERT INTO properties (
		host_id,
		owner_first_name,
		owner_last_name,
		property_name,
		category_id,
		default_check_in_time,
		default_check_out_time,
		property_description,
		government_type_id,
		government_id_number,
		government_id_url,
		amenities,
		housing_rules,
		address,
		city,
		state,
		postal_code,
		status
	)
	VALUES (
		$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,'pending'
	)
	RETURNING id;
	`
	var propertyID uuid.UUID
	err = tx.QueryRowContext(
		ctx,
		query,
		req.HostId,
		req.OwnerFirstName,
		req.OwnerLastName,
		req.PropertyName,
		req.CategoryId,
		req.CheckIn,
		req.CheckOut,
		req.Description,
		req.GovtId,
		req.GovtIdNum,
		req.GovtDoc,
		pq.Array(req.Amenities),
		pq.Array(req.HousingRules),
		req.Address,
		req.City,
		req.State,
		req.PostalCode,
	).Scan(&propertyID)

	if err != nil {
		return &propertypb.AddPropertyResponse{
			Message: "unable to insert to database",
		}, nil
	}

	// Insert documents
	for _, doc := range req.PropertyDocs {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO property_documents (property_id, document_name, document_url)
			 VALUES ($1,$2,$3)`,
			propertyID,
			doc.DocName,
			doc.Doc,
		)
		if err != nil {
			return &propertypb.AddPropertyResponse{
				Message: "unable to process property documents",
			}, nil
		}
	}

	// Insert images
	for _, img := range req.PropertyImages {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO property_images (property_id, image_name, image_url, image_label)
			 VALUES ($1,$2,$3,$4)`,
			propertyID,
			img.ImageName,
			img.Image,
			img.ImageLabel,
		)
		if err != nil {
			return &propertypb.AddPropertyResponse{
				Message: "unable to insert to property images",
			}, nil
		}
	}

	if err := tx.Commit(); err != nil {
		return &propertypb.AddPropertyResponse{
			Message: "unable to commit",
		}, nil
	}

	return &propertypb.AddPropertyResponse{
		Property: &propertypb.Property{
			Id:             propertyID.String(),
			HostId:         req.HostId,
			OwnerFirstName: req.OwnerFirstName,
			OwnerLastName:  req.OwnerLastName,
			PropertyName:   req.PropertyName,
			CategoryId:     req.CategoryId,
			AdminApproved:  false,
		},
		Status:  "SUCCESS",
		Message: "Property created successfully",
	}, nil
}
