package utils

import "real-estate-api/internal/model"

func ToDataTextDTO(textData *model.TextData) *model.TextDataDTO {
	return &model.TextDataDTO{
		ID:       textData.Model.ID,
		Title:    textData.Title,
		SubTitle: textData.SubTitle,
		Body:     textData.Body,
		ImageUrl: textData.ImageUrl,
		Session:  textData.Session,
	}
}

func ToDataTextsDTOs(textData []*model.TextData) *[]model.TextDataDTO {
	textDataDTOs := make([]model.TextDataDTO, len(textData))
	for i, textData := range textData {
		textDataDTOs[i] = *ToDataTextDTO(textData)
	}
	return &textDataDTOs
}
