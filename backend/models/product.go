package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	SKU        string   `json:"sku" gorm:"type:varchar(50);uniqueIndex;not null;comment:'Stock Keeping Unit/Barcode'"`
	Name       string   `json:"name" gorm:"type:varchar(255);not null;comment:'Product name'"`
	CategoryID uint     `json:"category_id" gorm:"comment:'Foreign key linking to Category'"`
	Category   Category `json:"category" gorm:"foreignKey:CategoryID"`
	Price      float64  `json:"price" gorm:"type:decimal(10,2);comment:'Selling price'"`
	Cost       float64  `json:"cost" gorm:"type:decimal(10,2);comment:'Purchase cost'"`
	Stock      int      `json:"stock" gorm:"type:int;default:0;comment:'Current stock level'"`
}
