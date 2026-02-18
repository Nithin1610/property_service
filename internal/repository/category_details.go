package repository

import (
	"context"
	"database/sql"
	"property_service_v1/internal/models"
)

func (r *propertyRepository) CategoryDetails(
	ctx context.Context,
	req *models.CategoryDetailsRequest,
) (*models.CategoryDetailsResponse, error) {

	response := &models.CategoryDetailsResponse{
		Details: []models.CategoryDetails{},
		Code:    200,
		Success: true,
		Errors:  []string{},
	}
	//Query to fetch category details
	query := `
	SELECT id,category_name,category_image,category_description FROM category_details`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			id          sql.NullInt64
			name        sql.NullString
			image       sql.NullString
			description sql.NullString
		)
		p := models.CategoryDetails{}
		err = rows.Scan(&id, &name, &image, &description)
		if err != nil {
			return nil, err
		}
		if id.Valid {
			p.Id = int(id.Int64)
		}
		if name.Valid {
			p.Name = name.String
		}
		if image.Valid{
			p.Image=image.String
		}
		if description.Valid{
			p.Description=description.String
		}
		response.Details = append(response.Details, p)
	}

	return response, nil

}
