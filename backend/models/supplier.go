package models

import "gorm.io/gorm"

// Supplier defines the vendor data model
type Supplier struct {
	gorm.Model
	Name          string `gorm:"type:varchar(255);not null;comment:'Supplier name'"`
	ContactPerson string `gorm:"type:varchar(100);comment:'Contact person name'"`
	Phone         string `gorm:"type:varchar(50);comment:'Contact phone'"`
}
