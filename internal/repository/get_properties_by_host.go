package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"property_service_v1/internal/models"
)

// Generic helper functions for nullable types
func assignNull[T any](valid bool, value T) T {
	if valid {
		return value
	}
	var zero T
	return zero
}

func assignNullPtr[T any](valid bool, value T) *T {
	if valid {
		return &value
	}
	return nil
}

// Custom converter functions for special cases
func assignNullStringArray(valid bool, value string) []string {
	if valid && value != "" {
		return strings.Split(value, ",")
	}
	return []string{}
}

func assignNullInt64String(valid bool, value int64) string {
	if valid {
		return fmt.Sprintf("%d", value)
	}
	return ""
}

func (r *propertyRepository) GetPropertiesByHost(
	ctx context.Context,
	req *models.GetPropertiesByHostRequest,
) (*models.GetPropertiesByHostResponse, error) {
	response := &models.GetPropertiesByHostResponse{
		Data: models.ResponseData{
			Properties: []models.Property{},
		},
		Code:    200,
		Success: true,
		Errors:  []string{},
	}

	// Validate host_id
	if req.HostID == "" {
		response.Code = 400
		response.Success = false
		response.Errors = append(response.Errors, "host_id is required")
		return response, nil
	}

	// Build query with filters and search
	query := `
		SELECT
			p.id,
			p.host_id,
			p.owner_first_name,
			p.owner_last_name,
			p.property_name,
			cd.category_name,
			p.property_description,
			p.address,
			p.city,
			p.state,
			p.postal_code,
			p.latitude,
			p.longitude,
			p.admin_approved,
			p.created_at,
			p.updated_at,
			p.default_check_in_time,
			p.default_check_out_time,
			p.government_type_id,
			p.government_id_number,
			p.government_id_url,
			p.amenities,
			p.housing_rules,
			p.cancellation_policy,
			p.status
		FROM properties p
		LEFT JOIN category_details cd ON p.category_id = cd.id
		WHERE p.host_id = $1 AND p.deleted_at IS NULL
	`

	args := []interface{}{req.HostID}
	argIndex := 2

	// Apply category filter
	if req.Filter.Category != "" {
		query += fmt.Sprintf(" AND cd.category_name ILIKE $%d", argIndex)
		args = append(args, "%"+req.Filter.Category+"%")
		argIndex++
	}

	// Apply status filter
	if req.Filter.Status != "" {
		query += fmt.Sprintf(" AND p.status = $%d", argIndex)
		args = append(args, req.Filter.Status)
		argIndex++
	}

	// Apply admin_approved filter
	if req.Filter.AdminApproved {
		query += fmt.Sprintf(" AND p.admin_approved = $%d", argIndex)
		args = append(args, req.Filter.AdminApproved)
		argIndex++
	}

	// Apply city filter
	if req.Filter.City != "" {
		query += fmt.Sprintf(" AND p.city ILIKE $%d", argIndex)
		args = append(args, "%"+req.Filter.City+"%")
		argIndex++
	}

	// Apply search filter (searches across property_name, description, address, city)
	if req.Search != "" {
		searchTerm := "%" + req.Search + "%"
		query += fmt.Sprintf(
			" AND (p.property_name ILIKE $%d OR p.property_description ILIKE $%d OR p.address ILIKE $%d OR p.city ILIKE $%d)",
			argIndex, argIndex+1, argIndex+2, argIndex+3,
		)
		args = append(args, searchTerm, searchTerm, searchTerm, searchTerm)
		argIndex += 4
	}

	query += " ORDER BY p.created_at DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		response.Code = 500
		response.Success = false
		response.Errors = append(response.Errors, fmt.Sprintf("database query error: %v", err))
		return response, nil
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id              string
			hostID          string
			ownerFirstName  sql.NullString
			ownerLastName   sql.NullString
			propertyName    string
			categoryName    sql.NullString
			description     sql.NullString
			address         sql.NullString
			city            sql.NullString
			state           sql.NullString
			postalCode      sql.NullString
			latitude        sql.NullFloat64
			longitude       sql.NullFloat64
			adminApproved   bool
			createdAt       time.Time
			updatedAt       time.Time
			checkIn         sql.NullString
			checkOut        sql.NullString
			govtTypeID      sql.NullInt64
			govtIdNum       sql.NullString
			govtDoc         sql.NullString
			amenities       sql.NullString
			housingRule     sql.NullString
			cancellationPol sql.NullString
			status          sql.NullString
		)

		err := rows.Scan(
			&id,
			&hostID,
			&ownerFirstName,
			&ownerLastName,
			&propertyName,
			&categoryName,
			&description,
			&address,
			&city,
			&state,
			&postalCode,
			&latitude,
			&longitude,
			&adminApproved,
			&createdAt,
			&updatedAt,
			&checkIn,
			&checkOut,
			&govtTypeID,
			&govtIdNum,
			&govtDoc,
			&amenities,
			&housingRule,
			&cancellationPol,
			&status,
		)

		if err != nil {
			response.Code = 500
			response.Success = false
			response.Errors = append(response.Errors, fmt.Sprintf("row scan error: %v", err))
			continue
		}

		p := models.Property{
			ID:            id,
			HostID:        hostID,
			Name:          propertyName,
			AdminApproved: adminApproved,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
		}

		// Set nullable fields using generic helpers
		p.OwnerFirstName = assignNull(ownerFirstName.Valid, ownerFirstName.String)
		p.OwnerLastName = assignNull(ownerLastName.Valid, ownerLastName.String)
		p.Description = assignNull(description.Valid, description.String)
		p.Address = assignNull(address.Valid, address.String)
		p.City = assignNull(city.Valid, city.String)
		p.State = assignNullPtr(state.Valid, state.String)
		p.Pincode = assignNullPtr(postalCode.Valid, postalCode.String)
		p.Latitude = assignNullPtr(latitude.Valid, latitude.Float64)
		p.Longitude = assignNullPtr(longitude.Valid, longitude.Float64)
		p.CheckInTime = assignNull(checkIn.Valid, checkIn.String)
		p.CheckOutTime = assignNull(checkOut.Valid, checkOut.String)
		p.GovernmentIDType = assignNullInt64String(govtTypeID.Valid, govtTypeID.Int64)
		p.GovernmentIDNumber = assignNull(govtIdNum.Valid, govtIdNum.String)
		p.GovernmentIDURL = assignNull(govtDoc.Valid, govtDoc.String)
		p.Amenities = assignNullStringArray(amenities.Valid, amenities.String)
		p.Rules = assignNullStringArray(housingRule.Valid, housingRule.String)
		p.CancellationPolicy = assignNull(cancellationPol.Valid, cancellationPol.String)
		p.Category = assignNull(categoryName.Valid, categoryName.String)
		p.Status = assignNull(status.Valid, status.String)

		// Fetch property images
		images, err := r.getPropertyImages(ctx, id)
		if err == nil {
			p.Images = images
		}

		// Fetch property documents
		docs, err := r.getPropertyDocuments(ctx, id)
		if err == nil {
			p.PropertyDocumentURLs = docs
		}

		response.Data.Properties = append(response.Data.Properties, p)
	}

	if err := rows.Err(); err != nil {
		response.Code = 500
		response.Success = false
		response.Errors = append(response.Errors, fmt.Sprintf("row iteration error: %v", err))
		return response, nil
	}

	return response, nil
}

func (r *propertyRepository) getPropertyImages(ctx context.Context, propertyID string) ([]string, error) {
	query := `
		SELECT image_url
		FROM property_images
		WHERE property_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []string
	for rows.Next() {
		var url sql.NullString
		if err := rows.Scan(&url); err != nil {
			continue
		}
		if url.Valid {
			images = append(images, url.String)
		}
	}

	return images, rows.Err()
}

func (r *propertyRepository) getPropertyDocuments(ctx context.Context, propertyID string) ([]string, error) {
	query := `
		SELECT document_url
		FROM property_documents
		WHERE property_id = $1 AND deleted_at IS NULL
	`

	rows, err := r.db.QueryContext(ctx, query, propertyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var documents []string
	for rows.Next() {
		var url sql.NullString
		if err := rows.Scan(&url); err != nil {
			continue
		}
		if url.Valid {
			documents = append(documents, url.String)
		}
	}

	return documents, rows.Err()
}
