package model

import "gorm.io/gorm"

type Person struct {
	gorm.Model
	Name    string `gorm:"size:150" json:"name"`
	ZipCode string `gorm:"type:varchar(20)" json:"zipCode"`
	Cpf     string `gorm:"type:varchar(14)" json:"cpf"`
	Email   string `gorm:"type:varchar(50)" json:"email"`
	Phone   string `gorm:"type:varchar(14)" json:"phone"`
}

type PersonDTO struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	ZipCode string `json:"zipCode"`
	Cpf     string `json:"cpf"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
}

type PersonRequest struct {
	ID      uint   `json:"personId"`
	Name    string `json:"name"`
	ZipCode string `json:"zipCode"`
	Cpf     string `json:"cpf"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
}
