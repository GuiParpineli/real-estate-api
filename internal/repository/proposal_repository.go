package repository

import "real-estate-api/internal/model"

type ProposalRepository interface {
	SaveProposition(proposition *model.Proposal) error
	GetProposition(id uint) (*model.Proposal, error)
	FindAllProposals() ([]*model.Proposal, error)
	UpdateProposal(proposition *model.Proposal) error
}
