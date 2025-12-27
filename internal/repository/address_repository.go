package repository

import "real-estate-api/internal/model"

type AddressRepository interface {
	SaveAddress(address *model.PropertyAddress) error
	GetAddress(street string) (*model.PropertyAddress, error)
	FindAllAddresses() ([]*model.PropertyAddress, error)
	UpdateAddress(address *model.PropertyAddress) error
}
