package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type imageHomeRepositoryImpl struct{}

func (i imageHomeRepositoryImpl) SaveImage(image *model.HomeImage) error {
	if err := data.DB.Create(&image).Error; err != nil {
		return err
	}
	return nil
}

func (i imageHomeRepositoryImpl) GetImage() (*model.HomeImage, error) {
	image := model.HomeImage{}
	if err := data.DB.First(&image).Error; err != nil {
		return nil, err
	}
	return &image, nil
}

func (i imageHomeRepositoryImpl) UpdateImage(image *model.HomeImage) error {
	if err := data.DB.Where("id = ?", image.ID).Updates(&image).Error; err != nil {
		return err
	}
	return nil
}

func NewImageHomeRepositoryImpl() ImageHomeRepository { return &imageHomeRepositoryImpl{} }
