package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	propertypb "property_service_v1/internal/proto"

	"github.com/lib/pq"
)

func (r *propertyRepository) GetPropertyByID(
	ctx context.Context,
	req *propertypb.GetPropertyByIdRequest,
) (*propertypb.GetPropertyByIdResponse, error) {
	fmt.Println("req", req)
	query := `
		SELECT
			id,
			host_id,
			owner_first_name,
			owner_last_name,
			property_name,
			category_id,
			property_description,
			address,
			city,
			state,
			postal_code,
			latitude,
			longitude,
			admin_approved,
			created_at,
			updated_at,
			default_check_in_time,
			default_check_out_time,
			government_type_id,
			government_id_number,
			government_id_url,
			amenities,
			housing_rules
		FROM properties
		WHERE id = $1
	`
	var (
		amenities   []string
		housingRule []string
	)

	var (
		categoryName sql.NullString
		description  sql.NullString
		address      sql.NullString
		city         sql.NullString
		state        sql.NullString
		postalCode   sql.NullString
		latitude     sql.NullFloat64
		longitude    sql.NullFloat64
		checkIn      sql.NullString
		checkOut     sql.NullString
		govtId       sql.NullString
		govtIdNum    sql.NullString
		govtDoc      sql.NullString
		// amenities   sql.NullString
		// housingRule sql.NullString
		createdAt  time.Time
		updatedAt  time.Time
		categoryID sql.NullInt64
		// imageId sql.NullInt64
		// imageName sql.NullString
		// imageUrl sql.NullString
		// imageLabel sql.NullString
	)
	p := &propertypb.Property{}
	docs := []*propertypb.PropertyImages{}
	err := r.db.QueryRowContext(ctx, query, req.PropertyId).Scan(
		&p.Id,
		&p.HostId,
		&p.OwnerFirstName,
		&p.OwnerLastName,
		&p.PropertyName,
		&categoryID,
		&description,
		&address,
		&city,
		&state,
		&postalCode,
		&latitude,
		&longitude,
		&p.AdminApproved,
		&createdAt,
		&updatedAt,
		&checkIn,
		&checkOut,
		&govtId,
		&govtIdNum,
		&govtDoc,
		pq.Array(&amenities),
		pq.Array(&housingRule),
	)

	if err != nil {
		fmt.Println("error", err)
		return nil, err
	}
	if categoryID.Valid {
		p.CategoryId = categoryID.Int64
	}
	if description.Valid {
		p.Description = description.String
	}
	if address.Valid {
		p.Address = address.String
	}
	if city.Valid {
		p.City = city.String
	}
	if state.Valid {
		p.State = state.String
	}
	if postalCode.Valid {
		p.PostalCode = postalCode.String
	}
	if latitude.Valid {
		p.Latitude = latitude.Float64
	}
	if longitude.Valid {
		p.Longitude = longitude.Float64
	}
	if checkIn.Valid {
		p.CheckIn = checkIn.String
	}
	if checkOut.Valid {
		p.CheckOut = checkOut.String
	}
	if govtId.Valid {
		p.GovtId = govtId.String
	}
	if govtIdNum.Valid {
		p.GovtIdNum = govtIdNum.String
	}
	if govtDoc.Valid {
		p.GovtDoc = govtDoc.String
	}

	p.Amenities = amenities

	p.HousingRules = housingRule

	category := `
	SELECT category_name FROM category_details WHERE id=$1`
	err = r.db.QueryRowContext(ctx, category, categoryID).Scan(&categoryName)
	if err != nil {
		fmt.Println("error", err)
		return nil, err
	}
	images := `SELECT id,image_name,image_url,image_label FROM property_images WHERE property_id=$1`
	rows, err := r.db.QueryContext(ctx, images, req.PropertyId)
	if err != nil {
		fmt.Println("images", err)
		return nil, err
	}
	for rows.Next() {
		var (
			imageID    sql.NullInt64
			imageName  sql.NullString
			imageURL   sql.NullString
			imageLabel sql.NullString
		)

		img := &propertypb.PropertyImages{}

		err = rows.Scan(
			&imageID,
			&imageName,
			&imageURL,

			&imageLabel,
		)
		if err != nil {
			return nil, err
		}

		if imageID.Valid {
			img.ImageId = imageID.Int64
		}
		if imageName.Valid {
			img.ImageName = imageName.String
		}
		if imageURL.Valid {
			img.Image = imageURL.String
		}
		if imageLabel.Valid {
			img.ImageLabel = imageLabel.String
		}

		docs = append(docs, img)
	}

	p.CategoryName = categoryName.String
	p.PropertyImages = docs

	p.CreatedAt = createdAt.Format(time.RFC3339Nano)
	p.UpdatedAt = updatedAt.Format(time.RFC3339Nano)

	return &propertypb.GetPropertyByIdResponse{
		Property: p,
		Status:   "SUCCESS",
		Message:  "Details Fetched Successfully",
	}, nil
}
