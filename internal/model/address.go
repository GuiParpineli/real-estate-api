package model

import (
	"database/sql"
	"gorm.io/gorm"
)

type PropertyAddress struct {
	gorm.Model
	Street     string         `gorm:"size:255" json:"street"`
	Number     string         `gorm:"size:20" json:"number"`
	City       string         `gorm:"size:100" json:"city"`
	State      string         `gorm:"size:2" json:"state"`
	ZipCode    string         `gorm:"size:20" json:"zipCode"`
	PropertyId *sql.NullInt64 `json:"propertyId"`
	Property   *Property      `gorm:"foreignKey:PropertyId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"property"`
}

type PropertyAddressDTO struct {
	ID          uint   `json:"id"`
	Street      string `json:"street"`
	Number      string `json:"number"`
	City        string `json:"city"`
	State       string `json:"state"`
	ZipCode     string `json:"zipCode"`
	PropertyDTO `json:"property"`
}
