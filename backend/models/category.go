package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name        string `gorm:"type:varchar(100);uniqueIndex;not null;comment:'Category name'"`
	Description string `gorm:"type:text;comment:'Category description'"`
}
