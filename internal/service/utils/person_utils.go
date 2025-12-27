package utils

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

func ToPersonDTO(p model.Person) *model.PersonDTO {
	return &model.PersonDTO{
		ID:      p.ID,
		Name:    p.Name,
		ZipCode: p.ZipCode,
		Cpf:     p.Cpf,
		Email:   p.Email,
		Phone:   p.Phone,
	}
}

func ToPersonDTOs(ps []*model.Person) []model.PersonDTO {
	personDTOs := make([]model.PersonDTO, len(ps))
	for i, p := range ps {
		personDTOs[i] = *ToPersonDTO(*p)
	}
	return personDTOs
}

func GetPerson(id *uint) *model.Person {
	person := &model.Person{}
	if err := data.DB.First(person, id); err != nil {
		return person
	}

	return person
}
