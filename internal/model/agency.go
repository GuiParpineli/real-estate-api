package model

import "gorm.io/gorm"

type Agency struct {
	gorm.Model
	Name        string `gorm:"size:150" json:"name"`
	Cnpj        string `gorm:"size:18" json:"cnpj"`
	LogoUrl     string `gorm:"size:255" json:"logoUrl"`
	Description string `gorm:"size:text" json:"description"`
}

type AgencyDTO struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Cnpj        string `json:"cnpj"`
	LogoUrl     string `json:"logoUrl"`
	Description string `json:"description"`
}

type AgencyRequest struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Cnpj        string `json:"cnpj"`
	LogoUrl     string `json:"logoUrl"`
	Description string `json:"description"`
}
