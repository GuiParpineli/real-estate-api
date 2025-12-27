package service

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"log"
	"mime/multipart"
	"os"
	"real-estate-api/internal/model"
	"real-estate-api/internal/repository"
	"real-estate-api/internal/service/utils"
)

type HomeImageService struct {
	repo repository.ImageHomeRepository
}

func NewHomeImageService(repo repository.ImageHomeRepository) *HomeImageService {
	return &HomeImageService{repo: repo}
}

// SaveImage godoc
// @Summary Add a new Image for home page
// @Description Save a new image te the database, including an uploaded file
// @Tags Imagem Principal
// @Accept multipart/form-data
// @Produce json
// @Param image formData file true "Image File"
// @Success 201 {object} model.HomeImageDTO
// @Failure 400 {object} map[string]string "Bad Request"
// @Failure 500 {object} map[string]string "Internal Server Error"
// @Router /api/v1/public/homeimage/ [post]
func (i HomeImageService) SaveImage(c *gin.Context) {
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("Failed to parse multipart form: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid Multipart Data"})
		return
	}

	file, header, err := c.Request.FormFile("image")
	if err != nil {
		log.Printf("Failed to get the uploaded file: %s", err.Error())
		c.JSON(400, gin.H{"message": "Logo file is required"})
		return
	}
	defer func(file multipart.File) {
		err := file.Close()
		if err != nil {
			log.Printf("Failed to close file: %s", err.Error())
		}
	}(file)

	imageHomeServerPath := "/app/images/home"
	logoFileName := fmt.Sprintf("%s", header.Filename)
	logoFileName = utils.ToSnakeCase(logoFileName)
	filePath := fmt.Sprintf("%s/%s", imageHomeServerPath, logoFileName)

	outFile, err := os.Create(filePath)
	if err != nil {
		log.Printf("Failed to save logo file: %s", err.Error())
		c.JSON(500, gin.H{"message": "Failed to save logo file"})
		return
	}
	defer func(outFile *os.File) {
		err := outFile.Close()
		if err != nil {

		}
	}(outFile)

	_, err = io.Copy(outFile, file)
	if err != nil {
		log.Printf("Failed to write file data: %s", err.Error())
		c.JSON(500, gin.H{"message": "Failed to write logo file"})
		return
	}

	image := model.HomeImage{
		Url: logoFileName,
	}

	if err := i.repo.SaveImage(&image); err != nil {
		log.Printf("Erro ao salvar imagem: %s", err.Error())
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}

	c.JSON(201, gin.H{"data": utils.ToImageDTO(&image)})
}

// UpdateImage godoc
// @Summary Update a new Image for home page
// @Description Update a new image te the database, including an uploaded file
// @Tags Imagem Principal
// @Accept multipart/form-data
// @Produce json
// @Param image formData file true "Image File"
// @Success 201 {object} model.HomeImageDTO
// @Failure 400 {object} map[string]string "Bad Request"
// @Failure 500 {object} map[string]string "Internal Server Error"
// @Router /api/v1/public/homeimage/ [put]
func (i HomeImageService) UpdateImage(c *gin.Context) {
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("Failed to parse multipart form: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid Multipart Data"})
		return
	}

	var image model.HomeImage

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer func(file multipart.File) {
			err := file.Close()
			if err != nil {
				log.Printf("Failed to close file: %s", err.Error())
			}
		}(file)

		image, err := i.repo.GetImage()
		imageHomeServerPath := "/app/images/home"
		logoFileName := fmt.Sprintf("%s", header.Filename)
		logoFileName = utils.ToSnakeCase(logoFileName)
		filePath := fmt.Sprintf("%s/%s", imageHomeServerPath, logoFileName)

		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("Erro ao salvar logo: %s", err.Error())
			c.JSON(500, gin.H{"message": "Failed to save logo file"})
			return
		}
		defer func(outFile *os.File) {
			err := outFile.Close()
			if err != nil {

			}
		}(outFile)
		_, err = io.Copy(outFile, file)
		if err != nil {
			log.Printf("Erro ao salvar logo: %s", err.Error())
			c.JSON(500, gin.H{"message": "Failed to save logo file"})
			return
		}
		image.Url = logoFileName
		image.ID = 1

		if err := i.repo.UpdateImage(image); err != nil {
			log.Printf("Erro ao atualizar imagem: %s", err.Error())
			c.JSON(500, gin.H{"message": "Internal server error"})
			return
		}
	}

	c.JSON(200, gin.H{"data": utils.ToImageDTO(&image)})
}

// GetImage godoc
// @Summary Retrieve an image
// @Description Get home image
// @Tags Imagem Principal
// @Produce json
// @Success 200 {object} model.HomeImageDTO
// @Failure 400 {object} map[string]string "Invalid"
// @Failure 404 {object} map[string]string "None image found "
// @Router /api/v1/public/homeimage/ [get]
func (i HomeImageService) GetImage(c *gin.Context) {
	image, err := i.repo.GetImage()
	if err != nil {
		log.Printf("Erro ao buscar imagem: %v", err)
		c.JSON(404, gin.H{"message": "None image found"})
		return
	}

	c.JSON(200, utils.ToImageDTO(image))
}
