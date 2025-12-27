package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type personRepository struct{}

func (p personRepository) SavePerson(person *model.Person) error {
	if err := data.DB.Where("cpf = ?", person.Cpf).FirstOrCreate(&person).Error; err != nil {
		return err
	}
	return nil
}

func (p personRepository) GetPerson(id uint) (*model.Person, error) {
	person := &model.Person{}
	err := data.DB.First(person, id).Error
	if err != nil {
		return nil, err
	}
	return person, nil
}

func (p personRepository) FindAllPersons() ([]*model.Person, error) {
	var persons []*model.Person
	err := data.DB.Find(&persons).Error
	if err != nil {
		return nil, err
	}
	return persons, nil
}

func (p personRepository) UpdatePerson(person *model.Person) error {
	if err := data.DB.Where("id = ?", person.ID).Updates(&person).Error; err != nil {
		return err
	}
	return nil
}

func NewPersonRepository() PersonRepository { return &personRepository{} }
