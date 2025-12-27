package service

import "C"
import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
	"real-estate-api/internal/model/types"
	"real-estate-api/internal/repository"
	"real-estate-api/internal/service/utils"
	"log"
	"strconv"
)

type ProposalService struct {
	repo repository.ProposalRepository
}

func NewProposalService(repo repository.ProposalRepository) *ProposalService {
	return &ProposalService{repo: repo}
}

// GetAllProposals godoc
// @Summary Endpoint para obter todas propostas
// @Schemes
// @Description Obtem todas as propostas geradas no site.
// @Tags Proposta
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} model.ProposalDTO
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /api/v1/proposals/ [get]
func (service *ProposalService) GetAllProposals(c *gin.Context) {
	proposals, err := service.repo.FindAllProposals()
	if err != nil {
		log.Printf("Erro ao buscar propostas: %s", err.Error())
		c.JSON(404, gin.H{"error": "None proposals found"})
		return
	}
	c.JSON(200, utils.ProposalsToDTOs(proposals))
}

// SaveProposal godoc
// @Summary Save a new proposition
// @Description Saves a new proposition using the provided details.
// @Tags Proposta
// @Accept json
// @Produce json
// @Param proposition body model.ProposalRequest true "Proposta a ser criada"
// @Success 200 {object} model.ProposalDTO
// @Failure 400 {object} map[string]string "Invalid request"
// @Router /api/v1/public/proposal/ [post]
func (service *ProposalService) SaveProposal(c *gin.Context) {

	var input model.ProposalRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid input data"})
		return
	}

	serial := utils.GetAddress(input.Serial)
	if serial.ID == 0 && serial.Street != "" {
		log.Printf("Empty address or invalid address")
		c.JSON(400, gin.H{"message": "Invalid address"})
		return
	}
	person := utils.GetPerson(input.PersonID)
	if person.ID == 0 {
		log.Printf("Erro ao buscar pessoa")
		c.JSON(404, gin.H{"message": "None person found with this ID"})
		return
	}
	if serial.ID == 0 && serial.Street != "" {
		serial.Street = input.Serial
		data.DB.Create(&serial)
	}
	newProposal := model.Proposal{
		PersonID:        person.ID,
		Person:          person,
		SerialID:        &serial.ID,
		Serial:          &serial,
		UtilizationType: types.GetUtilizationType(input.UtilizationType),
		IsCompleted:     input.IsCompleted,
		Status:          0,
	}

	if err := service.repo.SaveProposition(&newProposal); err != nil {
		log.Printf("Erro ao salvar proposta: %s", err.Error())
		c.JSON(500, gin.H{"message": "Error saving proposal"})
		return
	}

	c.JSON(201, gin.H{"data": utils.ToProposalDto(newProposal)})
}

// GetProposalById godoc
// @Summary Obter uma proposta específica
// @Description Busca uma proposta específica com base em seu ID.
// @Tags Proposta
// @Accept json
// @Produce json
// @Param id path int true "ID da proposta"
// @Success 200 {object} model.ProposalDTO
// @Failure 400 {object} map[string]string "Invalid vehicle ID"
// @Failure 500 {object} map[string]string "Error getting proposition"
// @Router /api/v1/public/proposal/{id} [get]
func (service *ProposalService) GetProposalById(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid proposal ID"})
		return
	}
	proposition, err := service.repo.GetProposition(uint(idUint))
	if err != nil {
		log.Printf("Erro ao buscar proposta: %s", err.Error())
		c.JSON(404, gin.H{"message": "None proposal found with this ID"})
		return
	}
	c.JSON(200, utils.ToProposalDto(*proposition))
}

// UpdateProposal godoc
// @Summary Atualizar dados de uma proposta
// @Description Atualiza as informações de uma proposta existente com base no ID fornecido.
// @Tags Proposta
// @Accept json
// @Produce json
// @Param proposition body model.ProposalRequest true "Dados atualizados da proposta"
// @Success 200 {object} model.ProposalRequest
// @Failure 400 {object} map[string]string "Invalid input data"
// @Failure 500 {object} map[string]string "Error updating proposition ou Error getting proposition"
// @Router /api/v1/public/proposal/ [put]
func (service *ProposalService) UpdateProposal(c *gin.Context) {
	var input model.ProposalRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid input data"})
		return
	}

	var modifiedProposal model.Proposal

	existingProposal, err := service.repo.GetProposition(input.Id)
	if err != nil {
		log.Printf("Erro ao buscar proposta: %s", err.Error())
		c.JSON(404, gin.H{"message": "Error fetching existing proposal"})
		return
	}
	serial := utils.GetAddressIDorNull(input.Serial, existingProposal)
	person := utils.GetPerson(input.PersonID)
	if person.ID == 0 {
		log.Printf("Erro ao buscar pessoa")
		c.JSON(404, gin.H{"message": "None person found with this ID"})
		return
	}
	modifiedProposal = model.Proposal{
		Model:           gorm.Model{ID: input.Id},
		SerialID:        &serial.ID,
		Serial:          serial,
		PersonID:        person.ID,
		Person:          person,
		UtilizationType: *utils.CheckTypeEmpty(types.GetUtilizationType(input.UtilizationType), &existingProposal.UtilizationType),
		IsCompleted:     input.IsCompleted,
		Status:          0,
	}

	if err := service.repo.UpdateProposal(&modifiedProposal); err != nil {
		log.Printf("Erro ao atualizar proposta: %s", err.Error())
		c.JSON(500, gin.H{"message": "Error updating proposal"})
		return
	}

	c.JSON(200, gin.H{"data": modifiedProposal})
	return
}
