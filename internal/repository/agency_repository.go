package repository

import "real-estate-api/internal/model"

type AgencyRepository interface {
	SaveAgency(agency *model.Agency) error
	GetAgency(id uint) (*model.Agency, error)
	FindAllAgencies() ([]*model.Agency, error)
	UpdateAgency(agency *model.Agency) error
	DeleteAgency(id uint) error
}
