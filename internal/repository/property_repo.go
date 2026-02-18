package repository

import (
	"context"
	"database/sql"

	"property_service_v1/internal/models"
	property "property_service_v1/internal/proto"
)

type PropertyRepository interface {
	AddProperty(
		ctx context.Context,
		req *property.AddPropertyRequest,
	) (*property.AddPropertyResponse, error)
	UpdateProperty(
		ctx context.Context,
		req *property.UpdatePropertyRequest,
	) (*property.UpdatePropertyResponse, error)
	GetPropertyByID(
		ctx context.Context,
		req *property.GetPropertyByIdRequest,
	) (*property.GetPropertyByIdResponse, error)
	GetPropertiesByHost(
		ctx context.Context,
		req *models.GetPropertiesByHostRequest,
	) (*models.GetPropertiesByHostResponse, error)
	DeleteProperty(
		ctx context.Context,
		req *models.DeletePropertyRequest,
	) (*models.DeletePropertyResponse, error)
	AddRooms(
		ctx context.Context,
		req *property.AddRoomRequest,
	) (*property.AddRoomResponse, error)
	CategoryDetails(
		ctx context.Context,
		req *models.CategoryDetailsRequest,
	) (*models.CategoryDetailsResponse, error)
}

type propertyRepository struct {
	db *sql.DB
}

func NewPropertyRepository(db *sql.DB) PropertyRepository {
	return &propertyRepository{db: db}
}
