package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type propertyRepository struct{}

func NewPropertyRepository() PropertyRepository { return &propertyRepository{} }

func (v propertyRepository) GetProperty(id uint) (*model.Property, error) {
	property := &model.Property{}
	err := data.DB.First(property, id).Error
	if err != nil {
		return nil, err
	}
	return property, nil
}

func (v propertyRepository) GetAllProperties() ([]*model.Property, error) {
	var properties []*model.Property
	if err := data.DB.Find(&properties).Error; err != nil {
		return nil, err
	}
	return properties, nil
}

func (v propertyRepository) UpdateProperty(property *model.Property) error {
	if err := data.DB.Where("id = ?", property.ID).Updates(&property).Error; err != nil {
		return err
	}
	data.DB.Save(&property)
	return nil
}

func (v propertyRepository) SaveProperty(property *model.Property) error {
	data.DB.Create(&property)
	return nil
}
