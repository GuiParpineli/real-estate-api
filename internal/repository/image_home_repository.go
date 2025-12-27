package repository

import "real-estate-api/internal/model"

type ImageHomeRepository interface {
	SaveImage(image *model.HomeImage) error
	GetImage() (*model.HomeImage, error)
	UpdateImage(image *model.HomeImage) error
}
