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
	"strconv"
)

type AgencyService struct {
	repo repository.AgencyRepository
}

func NewAgencyService(repo repository.AgencyRepository) *AgencyService {
	return &AgencyService{repo: repo}
}

// GetAllAgencies godoc
// @Summary Retrieve all agencies
// @Description Get all agencies from the database
// @Tags Agencies
// @Produce json
// @Success 200 {array} model.AgencyDTO
// @Failure 404 {object} map[string]string "[]"
// @Router /api/v1/public/agencies/ [get]
func (service *AgencyService) GetAllAgencies(c *gin.Context) {
	agencies, err := service.repo.FindAllAgencies()
	if err != nil {
		log.Printf("Erro ao buscar agency: %s", err.Error())
		c.JSON(404, gin.H{"data": "[]"})
		return
	}
	c.JSON(200, utils.ToAgenciesDTOs(agencies))
}

// GetAgencyById godoc
// @Summary Retrieve an agency by ID
// @Description Get details of a specific agency by providing an ID
// @Tags Agencies
// @Produce json
// @Param id path int true "Agency ID"
// @Success 200 {object} model.AgencyDTO
// @Failure 400 {object} map[string]string "Invalid agency ID"
// @Failure 404 {object} map[string]string "None agency found with this ID"
// @Router /api/v1/public/agency/{id} [get]
func (service *AgencyService) GetAgencyById(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid agency ID"})
		return
	}
	agency, err := service.repo.GetAgency(uint(idUint))
	if err != nil {
		log.Printf("Erro ao buscar agency: %s", err.Error())
		c.JSON(404, gin.H{"message": "None agency found with this ID"})
		return
	}
	c.JSON(200, utils.ToAgencyDTO(agency))
}

// SaveAgency godoc
// @Summary Add a new agency
// @Description Save a new agency to the database, including an uploaded logo file
// @Tags Agencies
// @Accept multipart/form-data
// @Produce json
// @Param name formData string true "Name of the Agency"
// @Param cnpj formData string true "CNPJ of the Agency"
// @Param description formData string false "Description of Agency"
// @Param logo formData file true "Logo File"
// @Success 201 {object} model.AgencyDTO
// @Failure 400 {object} map[string]string "Bad Request"
// @Failure 500 {object} map[string]string "Internal Server Error"
// @Router /api/v1/public/agency/ [post]
func (service *AgencyService) SaveAgency(c *gin.Context) {
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // Limit upload to 10MB
		log.Printf("Failed to parse multipart form: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid Multipart Data"})
		return
	}

	name := c.PostForm("name")
	cnpj := c.PostForm("cnpj")
	description := c.PostForm("description")

	file, header, err := c.Request.FormFile("logo")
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

	imageServerPath := "/app/images/agencies/logos"
	logoFileName := fmt.Sprintf("%s", header.Filename)
	logoFileName = utils.ToSnakeCase(logoFileName)
	filePath := fmt.Sprintf("%s/%s", imageServerPath, logoFileName)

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

	agency := model.Agency{
		Name:        name,
		Cnpj:        cnpj,
		LogoUrl:     logoFileName,
		Description: description,
	}

	if err := service.repo.SaveAgency(&agency); err != nil {
		log.Printf("Erro ao salvar agency: %s", err.Error())
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}

	c.JSON(201, gin.H{"data": utils.ToAgencyDTO(&agency)})
}

// UpdateAgency godoc
// @Summary Update a specific agency
// @Description Update the details of an existing agency by providing its data including an uploaded logo file
// @Tags Agencies
// @Accept multipart/form-data
// @Produce json
// @Param id formData int true "ID of the Agency"
// @Param name formData string false "Updated Name of the Agency"
// @Param cnpj formData string false "Updated CNPJ of the Agency"
// @Param description formData string false "Updated Description of Agency"
// @Param logo formData file false "Updated Logo File"
// @Success 200 {object} model.AgencyDTO
// @Failure 400 {object} map[string]string "Bad Request"
// @Failure 500 {object} map[string]string "Internal Server Error"
// @Router /api/v1/public/agency/ [put]
func (service *AgencyService) UpdateAgency(c *gin.Context) {
	id := c.PostForm("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Erro ao ler o ID: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid agency ID"})
		return
	}

	existingAgency, err := service.repo.GetAgency(uint(idUint))
	if err != nil {
		log.Printf("Erro ao buscar agency: %s", err.Error())
		c.JSON(404, gin.H{"message": "Agency not found"})
		return
	}

	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("Erro ao processar dados multipart: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid Multipart Data"})
		return
	}

	if name := c.PostForm("name"); name != "" {
		existingAgency.Name = name
	}
	if cnpj := c.PostForm("cnpj"); cnpj != "" {
		existingAgency.Cnpj = cnpj
	}
	if description := c.PostForm("description"); description != "" {
		existingAgency.Description = description
	}

	file, header, err := c.Request.FormFile("logo")
	if err == nil {
		defer func(file multipart.File) {
			err := file.Close()
			if err != nil {
				log.Printf("Failed to close file: %s", err.Error())
			}
		}(file)

		imageServerPath := "/app/images/agencys/logos"
		logoFileName := utils.ToSnakeCase(header.Filename)
		filePath := fmt.Sprintf("%s/%s", imageServerPath, logoFileName)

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
			log.Printf("Erro ao escrever arquivo de logo: %s", err.Error())
			c.JSON(500, gin.H{"message": "Failed to write logo file"})
			return
		}

		existingAgency.LogoUrl = logoFileName
	}

	if err := service.repo.UpdateAgency(existingAgency); err != nil {
		log.Printf("Erro ao atualizar agency: %s", err.Error())
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}

	c.JSON(200, gin.H{"data": utils.ToAgencyDTO(existingAgency)})
}

// DeleteAgency godoc
// @Summary Delete an agency by ID
// @Description Delete a specific agency by providing an ID
// @Tags Agencies
// @Produce json
// @Param id path int true "Agency ID"
// @Success 200 {object} map[string]string "Agency deleted successfully"
// @Failure 400 {object} map[string]string "Invalid agency ID"
// @Failure 404 {object} map[string]string "None agency found with this ID"
// @Router /api/v1/public/agency/{id} [delete]
func (service *AgencyService) DeleteAgency(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid agency ID"})
		return
	}
	agency, err := service.repo.GetAgency(uint(idUint))
	if err != nil {
		log.Printf("Erro ao buscar agency: %s", err.Error())
		c.JSON(404, gin.H{"message": "None agency found with this ID"})
		return
	}
	if err := service.repo.DeleteAgency(agency.ID); err != nil {
		log.Printf("Erro ao deletar agency: %s", err.Error())
		c.JSON(500, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(200, gin.H{"message": "Agency deleted successfully"})
}
