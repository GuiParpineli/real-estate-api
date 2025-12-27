package utils

import (
	"github.com/joho/godotenv"
	"real-estate-api/internal/model"
	"log"
	"os"
)

func ToAgencyDTO(agency *model.Agency) model.AgencyDTO {
	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Error loading .env file")
	}

	DirectoryPath := os.Getenv("DIRECTORY_IMAGE_SERVER")

	return model.AgencyDTO{
		ID:          agency.Model.ID,
		Name:        agency.Name,
		Cnpj:        agency.Cnpj,
		LogoUrl:     DirectoryPath + agency.LogoUrl,
		Description: agency.Description,
	}
}

func ToAgenciesDTOs(agencys []*model.Agency) []model.AgencyDTO {
	agencysDTO := make([]model.AgencyDTO, len(agencys))
	for i, agency := range agencys {
		agencysDTO[i] = ToAgencyDTO(agency)
	}
	return agencysDTO
}
