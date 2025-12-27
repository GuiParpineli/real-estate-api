package repository

import "real-estate-api/internal/model"

type PersonRepository interface {
	SavePerson(person *model.Person) error
	GetPerson(id uint) (*model.Person, error)
	FindAllPersons() ([]*model.Person, error)
	UpdatePerson(person *model.Person) error
}
