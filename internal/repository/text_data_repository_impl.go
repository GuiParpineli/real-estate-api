package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type textDataRepository struct{}

func (t textDataRepository) SaveTextData(textData *model.TextData) error {
	if err := data.DB.Create(&textData).Error; err != nil {
		return err
	}
	return nil
}

func (t textDataRepository) GetTextData(id uint) (*model.TextData, error) {
	var textData model.TextData
	if err := data.DB.First(&textData, id).Error; err != nil {
		return nil, err
	}
	return &textData, nil
}

func (t textDataRepository) FindAllTextData() ([]*model.TextData, error) {
	var textData []*model.TextData
	if err := data.DB.Find(&textData).Error; err != nil {
		return nil, err
	}
	return textData, nil
}

func (t textDataRepository) UpdateTextData(textData *model.TextData) error {
	if err := data.DB.Where("id = ?", textData.ID).Updates(&textData).Error; err != nil {
		return err
	}
	data.DB.Save(&textData)
	return nil
}

func NewTextDataRepository() TextDataRepository { return &textDataRepository{} }
