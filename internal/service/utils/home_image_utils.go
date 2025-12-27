package utils

import (
	"github.com/joho/godotenv"
	"real-estate-api/internal/model"
	"log"
	"os"
	"strings"
)

func ToImageDTO(input *model.HomeImage) *model.HomeImageDTO {
	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Error loading .env file")
	}

	DirectoryPath := os.Getenv("DIRECTORY_HOME_IMAGE_SERVER")

	return &model.HomeImageDTO{
		ID:  input.ID,
		Url: DirectoryPath + input.Url,
	}
}
func ToSnakeCase(input string) string {
	return strings.ReplaceAll(input, " ", "_")
}
