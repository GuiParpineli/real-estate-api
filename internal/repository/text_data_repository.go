package repository

import "real-estate-api/internal/model"

type TextDataRepository interface {
	SaveTextData(textData *model.TextData) error
	GetTextData(id uint) (*model.TextData, error)
	FindAllTextData() ([]*model.TextData, error)
	UpdateTextData(textData *model.TextData) error
}
