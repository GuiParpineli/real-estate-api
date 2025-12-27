package service

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"real-estate-api/internal/model"
	"real-estate-api/internal/repository"
	"real-estate-api/internal/service/utils"
	"log"
	"strconv"
)

type PropertyService struct {
	repo repository.PropertyRepository
}

func NewPropertyService(repo repository.PropertyRepository) *PropertyService {
	return &PropertyService{repo: repo}
}

// GetAllProperties godoc
// @Summary Endpoints para CRUD propriedades
// @Schemes
// @Description Obtém todas as propriedades
// @Tags Propriedade
// @Accept json
// @Produce json
// @Success 200 {array} model.PropertyDTO
// @Router /api/v1/public/properties/ [get]
func (service *PropertyService) GetAllProperties(c *gin.Context) {
	properties, err := service.repo.GetAllProperties()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, properties)
}

// GetProperty godoc
// @Summary Endpoint para obter uma propriedade pelo ID
// @Schemes
// @Description Obtém os detalhes de uma propriedade com base no ID fornecido
// @Tags Propriedade
// @Accept json
// @Produce json
// @Param id path int true "ID da propriedade"
// @Success 200 {object} model.PropertyDTO
// @Router /api/v1/public/property/{id} [get]
func (service *PropertyService) GetProperty(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{"message": "Invalid property ID"})
		return
	}
	property, err := service.repo.GetProperty(uint(idUint))
	if err != nil {
		c.JSON(404, gin.H{"message": "Property not found"})
		return
	}
	c.JSON(200, property)
}

// SaveProperty godoc
// @Summary Endpoint para criar uma nova propriedade
// @Schemes
// @Description Cria uma nova propriedade com base nos dados fornecidos
// @Tags Propriedade
// @Accept json
// @Produce json
// @Param property body model.PropertyDTO true "Dados da propriedade"
// @Success 200 {object} model.PropertyDTO
// @Failure 400 {string} map[string]string "error": "Invalid request payload"
// @Failure 500 {string} map[string]string "error": "Internal server error"
// @Router /api/v1/public/property/ [post]
func (service *PropertyService) SaveProperty(c *gin.Context) {
	var propertyDTO model.PropertyDTO
	if err := c.ShouldBindJSON(&propertyDTO); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}
	property := model.Property{
		Model:        gorm.Model{},
		PropertyType: propertyDTO.PropertyType,
		Area:         propertyDTO.Area,
		YearBuilt:    propertyDTO.YearBuilt,
		Construction: propertyDTO.Construction,
	}
	err := service.repo.SaveProperty(&property)
	if err != nil {
		log.Printf("Erro ao salvar propriedade: %s", err.Error())
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, utils.ToPropertyDto(&property))
}

// UpdateProperty godoc
// @Summary Endpoint para atualizar uma propriedade existente
// @Schemes
// @Description Atualiza os dados de uma propriedade com base no ID fornecido e nos dados do corpo da requisição
// @Tags Propriedade
// @Accept json
// @Produce json
// @Param id path int true "ID da propriedade"
// @Param property body model.PropertyDTO true "Dados atualizados da propriedade"
// @Success 200 {object} model.PropertyDTO
// @Failure 400 {string} map[string]string "error": "Invalid request payload"
// @Failure 404 {string} map[string]string  "error": "Property not found"
// @Failure 500 {string} map[string]string "error": "Internal server error"
// @Router /api/v1/public/property/{id} [put]
func (service *PropertyService) UpdateProperty(c *gin.Context) {
	var propertyDTO model.PropertyDTO
	if err := c.ShouldBindJSON(&propertyDTO); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	property := model.Property{
		Model:        gorm.Model{ID: propertyDTO.ID},
		PropertyType: propertyDTO.PropertyType,
		Area:         propertyDTO.Area,
		YearBuilt:    propertyDTO.YearBuilt,
		Construction: propertyDTO.Construction,
	}

	err := service.repo.UpdateProperty(&property)
	if err != nil {
		log.Printf("Erro ao atualizar propriedade: %s", err.Error())
		c.JSON(404, gin.H{"error": "Property not found"})
		return
	}

	c.JSON(201, utils.ToPropertyDto(&property))
}
