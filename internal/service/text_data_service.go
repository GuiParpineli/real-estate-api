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

type TextDataService struct {
	repo repository.TextDataRepository
}

func NewTextDataService(repo repository.TextDataRepository) *TextDataService {
	return &TextDataService{repo: repo}
}

// GetAllTextData obtém todos os registros de dados de texto disponíveis.
//
//	@Summary Obtém todos os dados de texto
//	@Description Retorna uma lista de todos os textos disponíveis no sistema.
//	@Tags Textos
//	@Produce json
//	@Success 200 {array} model.TextDataDTO
//	@Failure 404 {object} map[string]string "Not Found"
//	@Router /api/v1/public/textdatas/ [get]
func (service *TextDataService) GetAllTextData(c *gin.Context) {
	textData, err := service.repo.FindAllTextData()
	if err != nil {
		log.Printf("Erro ao buscar dados de texto: %s", err.Error())
		c.JSON(404, gin.H{"data": "[]"})
		return
	}
	c.JSON(200, utils.ToDataTextsDTOs(textData))
}

// GetTextDataById godoc
//
//	@Summary Obtém um dado de texto por ID
//	@Description Retorna um dado de texto do sistema correspondente ao ID informado.
//	@Tags Textos
//	@Param id path int true "ID do dado de texto"
//	@Produce json
//	@Success 200 {object}  model.TextDataDTO
//	@Failure 400 {object} map[string]string "Invalid request"
//	@Failure 404 {object} map[string]string "Not Found"
//	@Router /api/v1/public/textdata/{id} [get]
func (service *TextDataService) GetTextDataById(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid text data ID"})
		return
	}
	textData, err := service.repo.GetTextData(uint(idUint))
	if err != nil {
		log.Printf("Erro ao buscar dados de texto: %s", err.Error())
		c.JSON(404, gin.H{"message": "Text data not found"})
	}
	c.JSON(200, utils.ToDataTextDTO(textData))
}

// SaveTextData godoc
//
//	@Summary Salva novos dados de texto
//	@Description Permite criar um novo dado de texto no sistema.
//	@Tags Textos
//	@Accept json
//	@Produce json
//	@Param textData body model.TextDataRequest true "Dados de texto a serem criados"
//	@Success 201 {object} model.TextDataDTO
//	@Failure 400 {object} map[string]string "Invalid input data"
//	@Failure 500 {object} map[string]string "Error "
//	@Router /api/v1/public/textdata/ [post]
func (service *TextDataService) SaveTextData(c *gin.Context) {
	var textDataRequest model.TextDataRequest
	if err := c.ShouldBindJSON(&textDataRequest); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid input data"})
		return
	}

	textData := model.TextData{
		Title:    textDataRequest.Title,
		SubTitle: textDataRequest.SubTitle,
		Body:     textDataRequest.Body,
		ImageUrl: textDataRequest.ImageUrl,
		Session:  textDataRequest.Session,
	}

	if err := service.repo.SaveTextData(&textData); err != nil {
		log.Printf("Erro ao salvar dados de texto: %s", err.Error())
		c.JSON(500, gin.H{"message": "Error saving text data"})
	}
	c.JSON(201, gin.H{"data": utils.ToDataTextDTO(&textData)})
}

// UpdateTextData godoc
//
//	@Summary Atualiza um dado de texto
//	@Description Permite atualizar os campos de um dado de texto existente por ID.
//	@Tags Textos
//	@Accept json
//	@Produce json
//	@Param id path int true "ID do dado de texto a ser atualizado"
//	@Param textData body model.TextDataRequest true "Dados de texto atualizados"
//	@Success 201 {object} model.TextDataDTO
//	@Failure 400 {object} map[string]string "Invalid input data"
//	@Failure 500 {object} map[string]string "Internal Error"
//	@Router /api/v1/public/textdata/{id} [put]
func (service *TextDataService) UpdateTextData(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid text data ID"})
		return
	}

	var textDataRequest model.TextDataRequest
	if err := c.ShouldBindJSON(&textDataRequest); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid input data"})
	}

	textData := model.TextData{
		Model:    gorm.Model{ID: uint(idUint)},
		Title:    textDataRequest.Title,
		SubTitle: textDataRequest.SubTitle,
		Body:     textDataRequest.Body,
		ImageUrl: textDataRequest.ImageUrl,
		Session:  textDataRequest.Session,
	}

	if err := service.repo.UpdateTextData(&textData); err != nil {
		log.Printf("Erro ao atualizar dados de texto: %s", err.Error())
		c.JSON(500, gin.H{"message": "Error updating text data"})
		return
	}
	c.JSON(201, gin.H{"data": utils.ToDataTextDTO(&textData)})
}
