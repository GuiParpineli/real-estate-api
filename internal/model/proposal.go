package model

import (
	"gorm.io/gorm"
	"real-estate-api/internal/model/types"
)

type Proposal struct {
	gorm.Model
	PersonID        uint                  `json:"personId"`
	Person          *Person               `gorm:"foreignKey:PersonID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"person"`
	SerialID        *uint                 `json:"serialId"`
	Serial          *PropertyAddress      `gorm:"foreignKey:SerialID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"serial"`
	UtilizationType types.UtilizationType `gorm:"type:int" json:"utilizationType"`
	IsCompleted     bool                  `gorm:"type:boolean" json:"isCompleted"`
	Status          uint                  `gorm:"type:int" json:"status"`
}
type ProposalDTO struct {
	ID              uint               `json:"id"`
	PersonDTO       PersonDTO          `json:"person"`
	Serial          PropertyAddressDTO `json:"device"`
	UtilizationType string             `json:"utilizationType"`
	IsCompleted     bool               `json:"isCompleted"`
	Data            string             `json:"data"`
}
type ProposalRequest struct {
	Id              uint   `json:"id"`
	Serial          string `json:"serial"`
	PersonID        *uint  `json:"personId"`
	UtilizationType string ` json:"utilizationType"`
	IsCompleted     bool   `json:"isCompleted"`
}
