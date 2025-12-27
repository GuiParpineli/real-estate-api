package model

import "gorm.io/gorm"

type TextData struct {
	gorm.Model
	Title    string `gorm:"type:varchar(50)" json:"title"`
	SubTitle string `gorm:"type:varchar(50)" json:"subTitle"`
	Body     string `gorm:"type:text" json:"body"`
	ImageUrl string `gorm:"type:varchar(255)" json:"imageUrl"`
	Session  string `gorm:"type:varchar(50)" json:"session"`
}

type TextDataDTO struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	SubTitle string `json:"subTitle"`
	Body     string `json:"body"`
	ImageUrl string `json:"imageUrl"`
	Session  string `json:"session"`
}

type TextDataRequest struct {
	Title    string `json:"title"`
	SubTitle string `json:"subTitle"`
	Body     string `json:"body"`
	ImageUrl string `json:"imageUrl"`
	Session  string `json:"session"`
}
