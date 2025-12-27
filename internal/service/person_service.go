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

type PersonService struct {
	repo repository.PersonRepository
}

func NewPersonService(repo repository.PersonRepository) *PersonService {
	return &PersonService{repo: repo}
}

// GetAllPersons godoc
// @Summary      Retrieve all persons
// @Description  Endpoint to retrieve all registered persons from the database.
// @Tags         Pessoa
// @Produce      json
// @Success      200 {array} model.PersonDTO
// @Failure      404 {object} map[string]string "No persons found."
// @Router       /api/v1/public/persons/ [get]
func (p *PersonService) GetAllPersons(c *gin.Context) {
	persons, err := p.repo.FindAllPersons()
	if err != nil {
		log.Printf("Erro ao buscar pessoas: %s", err.Error())
		c.JSON(404, gin.H{"error": "None persons found"})
		return
	}
	c.JSON(200, gin.H{"data": utils.ToPersonDTOs(persons)})
}

// GetPerson godoc
// @Summary      Retrieve a person
// @Description  Get details of a person by ID.
// @Tags         Pessoa
// @Produce      json
// @Param        id   path      uint  true  "Person ID"
// @Success      200  {object} model.PersonDTO
// @Failure      400  {object} map[string]string "Invalid person ID."
// @Failure      404  {object} map[string]string "Person not found."
// @Router       /api/v1/public/person/{id} [get]
func (p *PersonService) GetPerson(c *gin.Context) {
	id := c.Param("id")
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{"message": "Invalid person ID"})
		return
	}
	person, err := p.repo.GetPerson(uint(idUint))
	if err != nil {
		c.JSON(404, gin.H{"message": "Person not found"})
		return
	}
	c.JSON(200, gin.H{"data": utils.ToPersonDTO(*person)})
}

// SavePerson godoc
// @Summary      Create a new person
// @Description  Create a new person and save them to the database.
// @Tags        Pessoa
// @Accept       json
// @Produce      json
// @Param        person body     model.PersonRequest true "Fields required to create a new person"
// @Success      200    {object} model.PersonDTO
// @Failure      400    {object} map[string]string "Invalid request payload."
// @Failure      500    {object} map[string]string "Error saving person to the database."
// @Router       /api/v1/public/person/ [post]
func (p *PersonService) SavePerson(c *gin.Context) {
	input := &model.PersonRequest{}
	if err := c.ShouldBindJSON(input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input payload"})
		return
	}

	_, err := utils.FormatCpf(&input.Cpf)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid CPF"})
		return
	}
	person := model.Person{
		Name:    input.Name,
		Cpf:     input.Cpf,
		Email:   input.Email,
		Phone:   input.Phone,
		ZipCode: input.ZipCode,
	}
	if err := p.repo.SavePerson(&person); err != nil {
		log.Printf("Erro ao salvar pessoa: %s", err.Error())
		c.JSON(500, gin.H{"error": "Error saving person"})
		return
	}

	c.JSON(200, gin.H{"data": utils.ToPersonDTO(person)})
}

// UpdatePerson godoc
// @Summary      Update an existing person
// @Description  Update the details of an existing person in the database.
// @Tags         Pessoa
// @Accept       json
// @Produce      json
// @Param        person body     model.PersonRequest true "Fields required to update a person"
// @Success      200    {object} model.PersonDTO
// @Failure      400    {object} map[string]string "Invalid request payload."
// @Failure      500    {object} map[string]string "Error updating person in the database."
// @Router       /api/v1/public/person/ [put]
func (p *PersonService) UpdatePerson(c *gin.Context) {
	input := model.PersonRequest{}
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	_, err := utils.FormatCpf(&input.Cpf)
	if err != nil {
		log.Printf("Erro ao ler dados: %s", err.Error())
		c.JSON(400, gin.H{"message": "Invalid CPF"})
		return
	}
	existingProposal, err := p.repo.GetPerson(input.ID)
	if err != nil {
		log.Printf("Erro ao buscar pessoa: %s", err.Error())
		c.JSON(404, gin.H{"message": "None person found with this ID"})
		return
	}
	person := model.Person{
		Model:   gorm.Model{ID: input.ID},
		Name:    input.Name,
		ZipCode: utils.IfStringEmpty(input.ZipCode, existingProposal.ZipCode),
		Cpf:     utils.IfStringEmpty(input.Cpf, existingProposal.Cpf),
		Email:   utils.IfStringEmpty(input.Email, existingProposal.Email),
		Phone:   utils.IfStringEmpty(input.Phone, existingProposal.Phone),
	}
	if err := p.repo.UpdatePerson(&person); err != nil {
		log.Printf("Erro ao atualizar pessoa: %s", err.Error())
		c.JSON(500, gin.H{"error": "Error updating person"})
		return
	}
	c.JSON(200, gin.H{"data": utils.ToPersonDTO(person)})
}
