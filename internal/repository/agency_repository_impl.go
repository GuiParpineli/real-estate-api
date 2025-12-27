package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type agencyRepository struct{}

func (i agencyRepository) DeleteAgency(id uint) error {
	if err := data.DB.Where("id = ?", id).Delete(&model.Agency{}).Error; err != nil {
		return err
	}
	return nil
}

func (i agencyRepository) SaveAgency(agency *model.Agency) error {
	if err := data.DB.Create(&agency).Error; err != nil {
		return err
	}
	return nil
}

func (i agencyRepository) GetAgency(id uint) (*model.Agency, error) {
	agency := &model.Agency{}
	err := data.DB.First(agency, id).Error
	if err != nil {
		return nil, err
	}
	return agency, nil
}

func (i agencyRepository) FindAllAgencies() ([]*model.Agency, error) {
	var agencys []*model.Agency
	err := data.DB.Find(&agencys).Error
	if err != nil {
		return nil, err
	}
	return agencys, nil
}

func (i agencyRepository) UpdateAgency(agency *model.Agency) error {
	if err := data.DB.Where("id = ?", agency.ID).Updates(&agency).Error; err != nil {
		return err
	}
	data.DB.Save(&agency)
	return nil
}

func NewAgencyRepository() AgencyRepository {
	return &agencyRepository{}
}
