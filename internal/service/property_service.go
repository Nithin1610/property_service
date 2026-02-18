package service

import (
	"errors"

	"property_service_v1/internal/repository"
)

var ErrPropertyNotFound = errors.New("property not found")

type PropertyService struct {
	repo repository.PropertyRepository
}

func NewPropertyService(repo repository.PropertyRepository) *PropertyService {
	return &PropertyService{repo: repo}
}

// func (s *PropertyService) GetProperty(ctx context.Context, propertyID string) (*property.Property, error) {
// 	p, err := s.repo.GetByID(ctx, propertyID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if p == nil {
// 		return nil, ErrPropertyNotFound
// 	}

// 	return p, nil
// }
