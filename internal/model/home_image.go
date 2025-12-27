package model

import "gorm.io/gorm"

type HomeImage struct {
	gorm.Model
	Url string `gorm:"type:varchar(255)" json:"url"`
}

type HomeImageDTO struct {
	ID  uint   `json:"id"`
	Url string `json:"url"`
}
