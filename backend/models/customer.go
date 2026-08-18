package models

import "gorm.io/gorm"

type Customer struct {
	gorm.Model
	Name    string `gorm:"type:varchar(255);not null;comment:'Customer/Company name'"`
	Phone   string `gorm:"type:varchar(50);comment:'Contact phone'"`
	Email   string `gorm:"type:varchar(100);comment:'Email address'"`
	Address string `gorm:"type:text;comment:'Detailed address'"`
}
