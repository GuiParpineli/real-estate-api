package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type addressRepository struct{}

func NewAddressRepository() AddressRepository {
	return &addressRepository{}
}

func (p addressRepository) SaveAddress(address *model.PropertyAddress) error {
	if err := data.DB.Create(&address).Error; err != nil {
		return err
	}
	return nil
}

func (p addressRepository) GetAddress(street string) (*model.PropertyAddress, error) {
	address := &model.PropertyAddress{}
	if err := data.DB.Preload("Property").Where("street = ?", street).First(&address).Error; err != nil {
		return nil, err
	}
	return address, nil
}

func (p addressRepository) FindAllAddresses() ([]*model.PropertyAddress, error) {
	var addresses []*model.PropertyAddress
	if err := data.DB.Preload("Property").Find(&addresses).Error; err != nil {
		return nil, err
	}
	return addresses, nil
}

func (p addressRepository) UpdateAddress(address *model.PropertyAddress) error {
	if err := data.DB.Where("id = ?", address.ID).Updates(&address).Error; err != nil {
		return err
	}
	data.DB.Save(&address)
	return nil
}
