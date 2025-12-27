package model

import (
	"gorm.io/gorm"
)

type Property struct {
	gorm.Model
	PropertyType string  `gorm:"type:varchar(255)" json:"propertyType"` // House, Apartment, etc.
	Area         float64 `gorm:"type:decimal(10,2)" json:"area"`
	YearBuilt    int     `gorm:"type:int" json:"yearBuilt"`
	Construction string  `gorm:"type:varchar(255)" json:"construction"` // Wood, Brick, etc.
}
type PropertyDTO struct {
	ID           uint    `json:"id"`
	PropertyType string  `json:"propertyType"`
	Area         float64 `json:"area"`
	YearBuilt    int     `json:"yearBuilt"`
	Construction string  `json:"construction"`
}
