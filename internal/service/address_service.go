package service

import (
	"real-estate-api/internal/model"
	"real-estate-api/internal/repository"
	"real-estate-api/internal/service/utils"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AddressService struct {
	repo repository.AddressRepository
}

func NewAddressService(repo repository.AddressRepository) *AddressService {
	return &AddressService{repo: repo}
}

// GetAllAddresses godoc
// @Summary Retorna todos os endereços cadastrados.
// @Description Obtém a lista de todos os endereços de propriedades.
// @Tags Endereço
// @Accept json
// @Produce json
// @Success 200 {array} model.PropertyAddressDTO
// @Failure 500 {object} map[string]string "Erro ao buscar endereços"
// @Router /api/v1/public/addresses/ [get]
func (service *AddressService) GetAllAddresses(c *gin.Context) {
	addresses, err := service.repo.FindAllAddresses()
	if err != nil {
		log.Printf("Erro ao buscar endereços: %s", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar endereços"})
		return
	}
	c.JSON(http.StatusOK, utils.AddressesToDTOs(addresses))
}

// GetAddressByStreet godoc
// @Summary Retorna um endereço específico pela rua.
// @Description Busca os detalhes de um endereço específico.
// @Tags Endereço
// @Accept json
// @Produce json
// @Param name path string true "Nome da rua"
// @Success 200 {object} model.PropertyAddressDTO
// @Failure 400 {object} map[string]string "Nome inválido"
// @Failure 404 {object} map[string]string "Endereço não encontrado"
// @Router /api/v1/public/address/{name} [get]
func (service *AddressService) GetAddressByStreet(c *gin.Context) {
	street := c.Param("name")
	if street == "" {
		log.Printf("Nome da rua vazio")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nome inválido"})
		return
	}

	address, err := service.repo.GetAddress(street)
	if err != nil {
		log.Printf("Erro ao buscar endereço: %s", err.Error())
		c.JSON(http.StatusNotFound, gin.H{"error": "Endereço não encontrado"})
		return
	}

	c.JSON(http.StatusOK, utils.ToAddressDTO(address))
}

// SaveAddress godoc
// @Summary Salva um novo endereço de propriedade.
// @Description Cria um novo endereço a partir das informações fornecidas.
// @Tags Endereço
// @Accept json
// @Produce json
// @Param address body model.PropertyAddressRequest true "Informações do endereço"
// @Success 201 {object} model.PropertyAddressDTO
// @Failure 400 {object} map[string]string "Erro de validação"
// @Failure 500 {object} map[string]string "Erro ao salvar endereço"
// @Router /api/v1/public/address/ [post]
func (service *AddressService) SaveAddress(c *gin.Context) {
	var input model.PropertyAddressRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}

	address := model.PropertyAddress{
		Street:     input.Street,
		Number:     input.Number,
		City:       input.City,
		State:      input.State,
		ZipCode:    input.ZipCode,
		PropertyId: utils.GetPropertyIdPointer(input.PropertyID),
	}

	if err := service.repo.SaveAddress(&address); err != nil {
		log.Printf(
			"Erro ao salvar endereço: %s",
			err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar endereço"})
		return
	}

	c.JSON(http.StatusCreated, utils.ToAddressDTO(&address))
}

// UpdateAddress godoc
// @Summary Atualiza um endereço existente.
// @Description Atualiza os dados de um endereço de propriedade com base no ID fornecido.
// @Tags Endereço
// @Accept json
// @Produce json
// @Param address body model.PropertyAddressRequest true "Dados do endereço atualizados"
// @Success 200 {object} model.PropertyAddressDTO
// @Failure 400 {object} map[string]string "Erro de validação"
// @Failure 500 {object} map[string]string "Erro ao atualizar endereço"
// @Router /api/v1/public/address/ [put]
func (service *AddressService) UpdateAddress(c *gin.Context) {
	var input model.PropertyAddressRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos"})
		return
	}

	address := model.PropertyAddress{
		Street:     input.Street,
		Number:     input.Number,
		City:       input.City,
		State:      input.State,
		ZipCode:    input.ZipCode,
		PropertyId: utils.GetPropertyIdPointer(input.PropertyID),
	}

	if err := service.repo.UpdateAddress(&address); err != nil {
		log.Printf(
			"Erro ao atualizar endereço: %s",
			err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar endereço"})
		return
	}

	c.JSON(http.StatusOK, utils.ToAddressDTO(&address))
}
