package repository

import (
	"context"
	propertypb "property_service_v1/internal/proto"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (r *propertyRepository) UpdateProperty(
	ctx context.Context,
	req *propertypb.UpdatePropertyRequest,
) (*propertypb.UpdatePropertyResponse, error) {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return &propertypb.UpdatePropertyResponse{
			Status:  "FAIL",
			Message: "unable to begin transaction",
		}, err
	}
	defer tx.Rollback()

	// Update main property table
	updateQuery := `
	UPDATE properties SET
		owner_first_name = $1,
		owner_last_name = $2,
		property_name = $3,
		category_id = $4,
		property_description = $5,
		address = $6,
		city = $7,
		state = $8,
		postal_code = $9,
		default_check_in_time = $10,
		default_check_out_time = $11,
		amenities = $12,
		housing_rules = $13,
		government_type_id = $14,
		government_id_number = $15,
		government_id_url = $16,
		updated_at = NOW()
	WHERE id = $17
	RETURNING id;
	`

	var propertyID uuid.UUID
	err = tx.QueryRowContext(
		ctx,
		updateQuery,
		req.OwnerFirstName,
		req.OwnerLastName,
		req.PropertyName,
		req.CategoryId,
		req.Description,
		req.Address,
		req.City,
		req.State,
		req.PostalCode,
		req.CheckIn,
		req.CheckOut,
		pq.Array(req.Amenities),
		pq.Array(req.HousingRules),
		req.GovtId,
		req.GovtIdNum,
		req.GovtDoc,
		req.PropertyId,
	).Scan(&propertyID)

	if err != nil {
		return &propertypb.UpdatePropertyResponse{
			Status:  "FAIL",
			Message: "property not found or update failed",
		}, nil
	}

	// Clear old documents
	_, err = tx.ExecContext(
		ctx,
		`DELETE FROM property_documents WHERE property_id = $1`,
		propertyID,
	)
	if err != nil {
		return &propertypb.UpdatePropertyResponse{
			Status:  "FAIL",
			Message: "failed to clear property documents",
		}, nil
	}

	// Insert new documents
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
			return &propertypb.UpdatePropertyResponse{
				Status:  "FAIL",
				Message: "failed to insert property documents",
			}, nil
		}
	}

	// Clear old images
	_, err = tx.ExecContext(
		ctx,
		`DELETE FROM property_images WHERE property_id = $1`,
		propertyID,
	)
	if err != nil {
		return &propertypb.UpdatePropertyResponse{
			Status:  "FAIL",
			Message: "failed to clear property images",
		}, nil
	}

	// Insert new images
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
			return &propertypb.UpdatePropertyResponse{
				Status:  "FAIL",
				Message: "failed to insert property images",
			}, nil
		}
	}

	if err := tx.Commit(); err != nil {
		return &propertypb.UpdatePropertyResponse{
			Status:  "FAIL",
			Message: "unable to commit transaction",
		}, nil
	}

	return &propertypb.UpdatePropertyResponse{
		Status:  "SUCCESS",
		Message: "Property updated successfully",
		Property: &propertypb.Property{
			Id:             propertyID.String(),
			OwnerFirstName: req.OwnerFirstName,
			OwnerLastName:  req.OwnerLastName,
			PropertyName:   req.PropertyName,
			CategoryId:     req.CategoryId,
		},
	}, nil
}
