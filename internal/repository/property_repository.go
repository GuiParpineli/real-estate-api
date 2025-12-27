package repository

import "real-estate-api/internal/model"

type PropertyRepository interface {
	SaveProperty(property *model.Property) error
	GetProperty(id uint) (*model.Property, error)
	GetAllProperties() ([]*model.Property, error)
	UpdateProperty(property *model.Property) error
}
