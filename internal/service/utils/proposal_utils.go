package utils

import (
	"database/sql"
	"real-estate-api/internal/model"
	"real-estate-api/internal/model/types"
)

func GetNullInt64FromInput(input uint, existing *sql.NullInt64) *sql.NullInt64 {
	if input == 0 {
		return existing
	}
	return &sql.NullInt64{Int64: int64(input)}
}

func CheckTypeEmpty(input types.UtilizationType, existing *types.UtilizationType) *types.UtilizationType {
	if input == 0 {
		return existing
	}
	return &input
}

func IfStringEmpty(input, existing string) string {
	if input == "" {
		return existing
	}
	return input
}
func ToProposalDto(proposal model.Proposal) model.ProposalDTO {
	if proposal.Serial == nil {
		proposal.Serial = &model.PropertyAddress{}
	}
	return model.ProposalDTO{
		ID:              proposal.Model.ID,
		PersonDTO:       *ToPersonDTO(*proposal.Person),
		Serial:          ToAddressDTO(proposal.Serial),
		UtilizationType: proposal.UtilizationType.String(),
		IsCompleted:     proposal.IsCompleted,
		Data:            proposal.Model.CreatedAt.Format("02/01/2006"),
	}
}

func ProposalsToDTOs(proposals []*model.Proposal) []model.ProposalDTO {
	proposalsDTO := make([]model.ProposalDTO, len(proposals))
	for i, proposal := range proposals {
		proposalsDTO[i] = ToProposalDto(*proposal)
	}
	return proposalsDTO
}
