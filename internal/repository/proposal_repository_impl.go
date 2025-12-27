package repository

import (
	"real-estate-api/internal/data"
	"real-estate-api/internal/model"
)

type proposalRepository struct{}

func NewPropositionRepository() ProposalRepository { return &proposalRepository{} }

func (p proposalRepository) SaveProposition(newProposal *model.Proposal) error {

	if newProposal.Serial.ID == 0 {
		if err := data.DB.Omit("SerialID").Create(&newProposal).Error; err != nil {
			return err
		}
		return nil
	}

	if err := data.DB.Create(&newProposal).Error; err != nil {
		return err
	}
	return nil
}

func (p proposalRepository) GetProposition(id uint) (*model.Proposal, error) {
	proposition := &model.Proposal{}
	if err := data.DB.Preload("Serial.Property").Preload("Person").First(proposition, id).Error; err != nil {
		return nil, err
	}
	return proposition, nil
}

func (p proposalRepository) FindAllProposals() ([]*model.Proposal, error) {
	var proposals []*model.Proposal
	err := data.DB.Preload("Serial.Property").Preload("Person").Find(&proposals).Error
	if err != nil {
		return nil, err
	}

	for _, proposal := range proposals {
		if proposal.Serial == nil || proposal.Serial.Property == nil {
			var id uint = 0
			proposal.SerialID = &id
			proposal.Serial = &model.PropertyAddress{}
		}
	}
	return proposals, nil
}

func (p proposalRepository) UpdateProposal(proposal *model.Proposal) error {
	if proposal.Serial.ID == 0 {
		if err := data.DB.Omit("SerialID").Where("id = ?", proposal.ID).Updates(&proposal).Error; err != nil {
			return err
		}
		return nil
	}

	if err := data.DB.Where("id = ?", proposal.ID).Updates(&proposal).Error; err != nil {
		return err
	}

	return nil
}
