package utils

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

func ToAddressDTO(address *model.PropertyAddress) model.PropertyAddressDTO {
	return model.PropertyAddressDTO{
		ID:          address.Model.ID,
		Street:      address.Street,
		Number:      address.Number,
		City:        address.City,
		State:       address.State,
		ZipCode:     address.ZipCode,
		PropertyDTO: ToPropertyDto(address.Property),
	}
}

func AddressesToDTOs(addresses []*model.PropertyAddress) []model.PropertyAddressDTO {
	addressesDTO := make([]model.PropertyAddressDTO, len(addresses))
	for i, address := range addresses {
		addressesDTO[i] = ToAddressDTO(address)
	}
	return addressesDTO
}

func GetAddressIDorNull(street string, existing *model.Proposal) *model.PropertyAddress {
	if street == "" {
		if existing.Serial == nil {
			return &model.PropertyAddress{}
		}
		return existing.Serial
	}
	address := model.PropertyAddress{}
	data.DB.Where("street = ?", street).First(&address)

	return &address
}

func GetAddress(street string) model.PropertyAddress {

	address := model.PropertyAddress{}
	data.DB.Where("street = ?", street).First(&address)

	if address.Street == "" {
		return model.PropertyAddress{}
	} else if address.ID == 0 && street != "" {
		data.DB.Create(&address)
	}

	return address
}
